#!/usr/bin/env bash
# Uji end to end Cari Jurnal ke internet sungguhan (Crossref wajib; OpenAlex,
# Brave dan SearXNG ikut bila kuncinya diisi). Dipakai GitHub Actions, tapi
# bisa juga dijalankan manual: ./scripts/e2e.sh
#
# Yang diuji:
#   1. impor daftar jurnal (CLI jurnal:impor)
#   2. pencarian dari CLI (cari:jurnal): artikel tersimpan, BibTeX dan RIS benar,
#      PDF open access terunduh
#   3. impor daftar SJR dan filter kuartil Scopus (Q1)
#   4. cek sumber dari jaringan ini (cek:sumber)
#   5. server web: halaman, API pencarian, polling sampai selesai, ekspor,
#      halaman Pengaturan (simpan, baca, kunci API tidak bocor)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="${E2E_DIR:-$(mktemp -d)}"
BIN="$WORK/cari-jurnal"
TOPIC="${E2E_TOPIC:-sistem informasi}"
TARGET="${E2E_TARGET:-3}"
PORT="${E2E_PORT:-18787}"

export CARI_JURNAL_HOME="$WORK/data"
export OPEN_BROWSER=false
export APP_PORT="$PORT"
# Hasil yang bisa diulang: peringkat dari daftar uji, bukan dari situs SINTA.
export SINTA_ONLINE="${SINTA_ONLINE:-false}"
# Garuda tidak bisa dijangkau dari server GitHub (koneksi habis waktu); diuji
# terpisah di job "situs Indonesia". Setel GARUDA=true untuk ikut diuji di sini.
export GARUDA="${GARUDA:-false}"
QTOPIC="${E2E_QTOPIC:-big data}"

fail() { echo "::error::$*"; exit 1; }
step() { echo; echo "==== $* ===="; }

step "Build"
(cd "$ROOT" && CGO_ENABLED=0 go build -o "$BIN" .)

step "Sumber aktif"
echo "Crossref: ya"
[ -n "${OPENALEX_API_KEY:-}" ] && echo "OpenAlex: ya" || echo "OpenAlex: dilewati (OPENALEX_API_KEY kosong)"
[ -n "${BRAVE_API_KEY:-}" ] && echo "Brave: ya" || echo "Brave: dilewati (BRAVE_API_KEY kosong)"
[ -n "${SEARXNG_URL:-}" ] && echo "SearXNG: ya" || echo "SearXNG: dilewati (SEARXNG_URL kosong)"

step "Impor daftar jurnal uji"
"$BIN" artisan jurnal:impor --berkas="$ROOT/testdata/e2e/sinta.csv" --jenis=sinta | tee "$WORK/impor.log"

step "Cari dari CLI: \"$TOPIC\", $TARGET artikel, SINTA"
"$BIN" artisan cari:jurnal --topik="$TOPIC" --jumlah="$TARGET" --jenis=sinta | tee "$WORK/cari.log"

BIB="$(ls "$CARI_JURNAL_HOME"/ekspor/pencarian-*.bib | head -1)"
RIS="$(ls "$CARI_JURNAL_HOME"/ekspor/pencarian-*.ris | head -1)"
[ -f "$BIB" ] || fail "berkas BibTeX tidak dibuat"
[ -f "$RIS" ] || fail "berkas RIS tidak dibuat"

n_bib=$(grep -c '^@article{' "$BIB" || true)
n_ris=$(grep -c '^TY  - JOUR' "$RIS" || true)
n_doi=$(grep -c '^  doi = ' "$BIB" || true)
echo "BibTeX: $n_bib entri ($n_doi ber-DOI), RIS: $n_ris entri"
[ "$n_bib" -ge "$TARGET" ] || fail "BibTeX hanya berisi $n_bib dari $TARGET artikel"
[ "$n_ris" -eq "$n_bib" ] || fail "jumlah entri RIS ($n_ris) beda dengan BibTeX ($n_bib)"
grep -q '^ER  - ' "$RIS" || fail "RIS tanpa penutup ER"
grep -q 'SINTA' "$BIB" || fail "BibTeX tidak mencatat peringkat SINTA"

if command -v sqlite3 >/dev/null; then
  n_db=$(sqlite3 "$CARI_JURNAL_HOME/cari-jurnal.db" "select count(*) from articles;")
  echo "Database: $n_db artikel"
  [ "$n_db" -ge "$TARGET" ] || fail "database hanya berisi $n_db artikel"
fi

n_pdf=0
for f in "$CARI_JURNAL_HOME"/pdf/*.pdf; do
  [ -f "$f" ] || continue
  head -c 4 "$f" | grep -q '%PDF' || fail "$(basename "$f") bukan PDF"
  n_pdf=$((n_pdf + 1))
done
echo "PDF open access terunduh: $n_pdf"
[ "$n_pdf" -ge 1 ] || fail "tidak ada PDF open access yang terunduh"

step "Impor daftar SJR uji dan cari Scopus Q1: \"$QTOPIC\", 2 artikel"
"$BIN" artisan jurnal:impor --berkas="$ROOT/testdata/e2e/sjr.csv" --jenis=sjr | tee "$WORK/impor-sjr.log"
grep -q '2 ISSN' "$WORK/impor-sjr.log" || fail "impor SJR tidak membaca 2 ISSN"
"$BIN" artisan cari:jurnal --topik="$QTOPIC" --jumlah=2 --jenis=q1 | tee "$WORK/cari-q1.log"
QBIB="$(ls -t "$CARI_JURNAL_HOME"/ekspor/pencarian-*.bib | head -1)"
[ "$QBIB" != "$BIB" ] || fail "pencarian Q1 tidak membuat berkas ekspor baru"
n_q=$(grep -c '^@article{' "$QBIB" || true)
echo "Artikel Scopus Q1: $n_q"
[ "$n_q" -ge 2 ] || fail "pencarian Q1 hanya menemukan $n_q dari 2 artikel"
grep -q 'Scopus Q1' "$QBIB" || fail "BibTeX tidak mencatat kuartil Q1"
grep -q 'SINTA' "$QBIB" && fail "pencarian Q1 memuat artikel SINTA yang tidak diminta"

step "Cek sumber dari jaringan ini"
"$BIN" artisan cek:sumber | tee "$WORK/cek-sumber.log"
grep -Eq '^OK +Crossref' "$WORK/cek-sumber.log" || fail "cek:sumber tidak melaporkan Crossref OK"

step "Server web"
"$BIN" > "$WORK/server.log" 2>&1 &
SERVER=$!
trap 'kill $SERVER 2>/dev/null || true' EXIT
URL="http://127.0.0.1:$PORT"
for _ in $(seq 1 60); do curl -fs "$URL/api/settings" >/dev/null 2>&1 && break; sleep 1; done
curl -fs "$URL/" > "$WORK/halaman.html"
grep -q 'Cari Jurnal' "$WORK/halaman.html" || { cat "$WORK/server.log"; fail "halaman utama tidak tampil"; }
grep -q 'id="settingsPage"' "$WORK/halaman.html" || fail "halaman Pengaturan tidak ada"
grep -q 'value="q1"' "$WORK/halaman.html" || fail "pilihan kuartil Q1 tidak ada di formulir"
curl -fs "$URL/api/settings" | jq .

ID=$(curl -fs -X POST "$URL/api/searches" -H 'Content-Type: application/json' \
  -d "$(jq -nc --arg t "$TOPIC" '{topic:$t,target:2,ranks:"sinta",only_oa:true}')" | jq -r '.data.id')
[ -n "$ID" ] && [ "$ID" != "null" ] || fail "API tidak membuat pencarian"
echo "Pencarian #$ID dibuat"
status=""
for _ in $(seq 1 300); do
  status=$(curl -fs "$URL/api/searches/$ID" | jq -r '.data.status')
  case "$status" in selesai|gagal|dibatalkan) break ;; esac
  sleep 2
done
curl -fs "$URL/api/searches/$ID" | jq '{status: .data.status, found: .data.found, message: .data.message, articles: [.articles[] | {title, journal, year, doi, sinta, is_oa, pdf_path}]}'
[ "$status" = "selesai" ] || { curl -fs "$URL/api/searches/$ID" | jq -r '.data.log'; fail "pencarian lewat API berstatus '$status'"; }
found=$(curl -fs "$URL/api/searches/$ID" | jq -r '.data.found')
[ "$found" -ge 2 ] || { curl -fs "$URL/api/searches/$ID" | jq -r '.data.log'; fail "API hanya menemukan $found dari 2 artikel"; }
curl -fs "$URL/api/searches/$ID/export/bibtex" | grep -q '^@article{' || fail "ekspor BibTeX lewat API gagal"
curl -fs "$URL/api/searches/$ID/export/ris" | grep -q '^TY  - JOUR' || fail "ekspor RIS lewat API gagal"
pdf=$(curl -fs "$URL/api/searches/$ID" | jq -r '[.articles[] | select(.pdf_path != "") | .pdf_path][0] // empty')
if [ -n "$pdf" ]; then
  curl -fs -o "$WORK/lewat-web.pdf" "$URL/pdf/$(basename "$pdf")" || fail "PDF tidak bisa dibuka lewat /pdf"
  head -c 4 "$WORK/lewat-web.pdf" | grep -q '%PDF' || fail "/pdf tidak mengirim berkas PDF"
fi

step "Halaman Pengaturan lewat API"
put() { curl -s -o "$WORK/put.json" -w '%{http_code}' -X PUT "$URL/api/settings" -H 'Content-Type: application/json' -d "$1"; }
code=$(put '{"default_topic":"uji e2e","default_target":7,"default_ranks":"sinta1-2,q1","openalex_api_key":"kunci-uji-rahasia"}')
[ "$code" = 200 ] || { cat "$WORK/put.json"; fail "menyimpan pengaturan gagal ($code)"; }
S="$(curl -fs "$URL/api/settings")"
jq '.values' <<<"$S"
[ "$(jq -r .values.default_target <<<"$S")" = 7 ] || fail "jumlah bawaan tidak tersimpan"
[ "$(jq -r .values.default_ranks <<<"$S")" = "sinta1-2,q1" ] || fail "jenis bawaan tidak tersimpan"
[ "$(jq -r .values.default_topic <<<"$S")" = "uji e2e" ] || fail "topik bawaan tidak tersimpan"
[ "$(jq -r .values.openalex_api_key_set <<<"$S")" = true ] || fail "kunci OpenAlex tidak tercatat"
grep -q 'kunci-uji-rahasia' <<<"$S" && fail "kunci API terkirim ke browser"
code=$(put '{"default_ranks":"bukan-peringkat"}')
[ "$code" = 422 ] || fail "isian jenis yang salah tidak ditolak ($code)"
code=$(put '{"max_requests":5}')
[ "$code" = 422 ] || fail "batas permintaan di bawah minimum tidak ditolak ($code)"
code=$(put '{"openalex_api_key":null,"default_topic":null,"default_target":null,"default_ranks":null}')
[ "$code" = 200 ] || fail "menghapus pengaturan gagal ($code)"
grep -q 'kunci-uji-rahasia' "$CARI_JURNAL_HOME/settings.json" && fail "kunci API tidak terhapus"

step "Cek sumber lewat API"
curl -fs -X POST "$URL/api/sources/check" | tee "$WORK/cek-sumber.json" | jq -r '.sources[] | "\(.status)\t\(.name)\t\(.detail)"'
[ "$(jq -r '.sources[] | select(.name=="Crossref") | .status' "$WORK/cek-sumber.json")" = ok ] || fail "API cek sumber tidak melaporkan Crossref OK"

step "Hasil"
echo "Semua uji end to end lulus."
echo "--- BibTeX ---"; cat "$BIB"
