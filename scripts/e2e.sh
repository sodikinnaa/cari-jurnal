#!/usr/bin/env bash
# Uji end to end Cari Jurnal ke internet sungguhan (Crossref wajib; OpenAlex,
# Brave dan SearXNG ikut bila kuncinya diisi). Dipakai GitHub Actions, tapi
# bisa juga dijalankan manual: ./scripts/e2e.sh
#
# Yang diuji:
#   1. impor daftar jurnal (CLI jurnal:impor)
#   2. pencarian dari CLI (cari:jurnal): artikel tersimpan, BibTeX dan RIS benar,
#      PDF open access terunduh
#   3. server web: halaman, API pencarian, polling sampai selesai, ekspor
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

step "Server web"
"$BIN" > "$WORK/server.log" 2>&1 &
SERVER=$!
trap 'kill $SERVER 2>/dev/null || true' EXIT
URL="http://127.0.0.1:$PORT"
for _ in $(seq 1 60); do curl -fs "$URL/api/settings" >/dev/null 2>&1 && break; sleep 1; done
curl -fs "$URL/" | grep -q 'Cari Jurnal' || { cat "$WORK/server.log"; fail "halaman utama tidak tampil"; }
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

step "Hasil"
echo "Semua uji end to end lulus."
echo "--- BibTeX ---"; cat "$BIB"
