# Cari Jurnal

Aplikasi desktop open source untuk **mencari artikel dari jurnal terindeks SINTA dan Scopus secara otomatis**. Kamu cukup mengisi topik, jumlah artikel, dan jenis jurnal yang diinginkan. Mesin Cari Jurnal lalu mencari sendiri, mengecek peringkat jurnalnya, membuang duplikat, dan terus mencari dengan cara lain sampai jumlahnya terpenuhi.

Tanpa AI. Semua langkahnya bisa dilacak: dari mana artikel ditemukan, kenapa diterima, dan dari mana peringkat jurnalnya diketahui.

Dibuat dengan [Goravel](https://www.goravel.dev) (framework Go bergaya Laravel). Hasilnya satu berkas executable untuk Windows, macOS, dan Linux, dengan tampilan yang dibuka di browser. Semua data tersimpan di laptopmu sendiri.

> Status: **tahap awal (v0.1)**. Mesin inti, tampilan web, CLI, ekspor, dan unduh PDF sudah jalan dan teruji. Beberapa bagian masih eksperimental, lihat [Peta jalan](#peta-jalan).

## Masalah yang diselesaikan

Mahasiswa, dosen, dan peneliti di Indonesia sering diminta memakai referensi dari jurnal **terakreditasi SINTA** atau **terindeks Scopus**. Mencarinya manual itu melelahkan: cari di Google Scholar, buka satu per satu, cek ISSN jurnalnya di situs SINTA atau daftar Scopus, catat sitasinya, unduh PDF-nya, lalu ulangi sampai jumlahnya cukup.

Cari Jurnal mengerjakan semua itu sekaligus dan menyimpan hasilnya dalam format yang bisa langsung dimasukkan ke Mendeley, Zotero, atau EndNote.

## Fitur

- **Pencarian otonom**: isi topik, jumlah artikel (1 sampai 500), jenis jurnal (Scopus, Scopus Q1 sampai Q4, SINTA 1 sampai 6), rentang tahun, dan pilihan hanya open access. Mesin berhenti sendiri saat jumlahnya tercapai.
- **Banyak sumber, bertahap**: API terbuka Crossref dan OpenAlex, pencarian per jurnal yang cocok dengan topik, portal Garuda, lalu "dorking" lewat mesin pencari web bila hasil belum cukup.
- **Verifikasi peringkat**: dari daftar Scopus, SJR (kuartil), dan SINTA yang kamu impor, ditambah pengecekan ke situs SINTA per ISSN (hasilnya disimpan supaya tiap ISSN cukup dicek sekali). Bila situs SINTA menolak akses, pengecekan online berhenti sendiri dan aplikasi memberi tahu.
- **Penyaring kuartil Scopus**: Q1 sampai Q4, dibaca dari daftar SJR (SCImago) yang diimpor.
- **Tanpa duplikat**: berdasarkan DOI dan judul yang dinormalkan.
- **Ekspor BibTeX dan RIS** untuk Mendeley, Zotero, EndNote, dan LaTeX.
- **Unduh PDF otomatis** untuk artikel open access ke satu folder. Bila tautan PDF dari sumber rusak, aplikasi mencari cadangannya lewat [Unpaywall](https://unpaywall.org) dan tag `citation_pdf_url` di halaman artikel. Artikel berbayar cukup dicatat tautannya.
- **Halaman Pengaturan** di tampilan web: topik, jumlah, dan jenis bawaan, kunci API, sumber yang aktif, dan tombol cek sumber mana yang bisa dijangkau dari jaringanmu.
- **Tersimpan lokal** di SQLite, tidak perlu server atau akun.
- **Sopan ke sumber data**: menghormati `robots.txt`, membatasi laju per situs, tidak menembus paywall atau CAPTCHA.
- **Tampilan web dan CLI**: pakai lewat browser, atau dari terminal untuk otomatisasi.

## Cara kerja

```
           Topik, jumlah, jenis (Scopus / SINTA 1-6), tahun
                               |
                               v
  +--------------------- Rencana pencarian ----------------------+
  | 1. Crossref (kata kunci)          gratis, tanpa kunci        |
  | 2. OpenAlex (kata kunci)          kunci API gratis           |
  | 3. Per jurnal: jurnal SINTA/Scopus yang namanya cocok topik  |
  | 4. Garuda + dorking web (SearXNG / Brave) -> baca tag meta   |
  | 5. Crossref diperluas (halaman lebih dalam)                  |
  +--------------------------------------------------------------+
                               |  untuk tiap kandidat
                               v
     buang duplikat (DOI / judul) -> cek tahun
       -> cek peringkat jurnal lewat ISSN -> cocok dengan filter?
       -> open access? (sumber, lalu Unpaywall)
                               |
                ya: simpan ke SQLite, unduh PDF bila open access
                               |
            jumlah tercapai? berhenti. belum? langkah berikutnya
```

Langkah 4 adalah bagian "dorking". Mesin menyusun kueri seperti:

```
"analisis sentimen" inurl:"article/view" site:ac.id
"analisis sentimen" "terakreditasi" "SINTA" jurnal
"analisis sentimen" filetype:pdf site:ac.id jurnal
```

Hasilnya dibuka satu per satu (bila `robots.txt` mengizinkan), lalu metadata artikel dibaca dari tag `citation_*` yang dipasang hampir semua jurnal OJS, ScienceDirect, Springer, dan penerbit lain. Bila ada DOI, metadata dilengkapi dari Crossref.

### Kenapa tidak menggores Google langsung?

Menggores halaman hasil Google melanggar ketentuan layanannya dan hampir selalu berakhir di CAPTCHA. Google Custom Search JSON API juga dihentikan per 1 Januari 2027. Karena itu Cari Jurnal memakai jalur resmi:

| Sumber | Biaya | Dipakai untuk |
| --- | --- | --- |
| [Crossref REST API](https://www.crossref.org/documentation/retrieve-metadata/rest-api/) | Gratis, tanpa kunci | Sumber utama. Hampir semua jurnal Indonesia ber-DOI terdaftar di Crossref |
| [Unpaywall](https://unpaywall.org/products/api) | Gratis, cukup email | Mencari PDF open access legal untuk artikel ber-DOI |
| [Garuda](https://garuda.kemdiktisaintek.go.id) | Gratis | Artikel jurnal Indonesia, termasuk yang belum ber-DOI |
| [OpenAlex](https://developers.openalex.org) | Kunci API gratis tanpa kartu (jatah USD 1 per hari) | Pencarian tambahan dan tautan PDF open access |
| [SearXNG](https://docs.searxng.org) | Gratis, dipasang sendiri | Dorking lewat banyak mesin pencari sekaligus |
| [Brave Search API](https://brave.com/search/api/) | Daftar pakai kartu kredit, kredit USD 5 per bulan | Dorking (`site:`, `inurl:`, `filetype:`) |
| [SINTA](https://sinta.kemdiktisaintek.go.id) | Gratis | Cek akreditasi per ISSN (eksperimental) |
| [Scopus Source List](https://www.elsevier.com/products/scopus/content) | Gratis, unduh manual | Daftar jurnal Scopus yang diimpor |
| [SCImago Journal Rank](https://www.scimagojr.com/journalrank.php) | Gratis, unduh manual | Kuartil Q1 sampai Q4 jurnal Scopus |

Hanya Crossref yang wajib, dan aplikasi sudah berfungsi penuh tanpa kunci berbayar: Crossref, Garuda, dan Unpaywall gratis, SearXNG bisa dipasang sendiri. OpenAlex dan Brave opsional. Semua diatur di halaman **Pengaturan** atau di `.env`.

#### Jalankan SearXNG sendiri (gratis)

```bash
mkdir searxng && cat > searxng/settings.yml <<'YML'
use_default_settings: true
server:
  secret_key: "ganti-dengan-teks-acak"
  limiter: false
search:
  formats: [html, json]
YML
docker run -d --name searxng -p 8888:8080 -v "$PWD/searxng/settings.yml:/etc/searxng/settings.yml:ro" searxng/searxng
```

Lalu isi **Alamat SearXNG** di Pengaturan dengan `http://localhost:8888`.

## Instalasi

### Unduh executable

Unduh berkas untuk sistem operasimu dari halaman [Releases](https://github.com/sodikinnaa/cari-jurnal/releases) (tersedia setelah rilis pertama dibuat):

| Sistem | Berkas |
| --- | --- |
| Windows | `cari-jurnal-<versi>-windows-amd64.exe` |
| macOS (Apple Silicon) | `cari-jurnal-<versi>-darwin-arm64` |
| macOS (Intel) | `cari-jurnal-<versi>-darwin-amd64` |
| Linux | `cari-jurnal-<versi>-linux-amd64` |

Lalu jalankan:

- **Windows**: klik dua kali berkas `.exe`. Bila muncul peringatan SmartScreen, pilih *More info* lalu *Run anyway* (berkas belum ditandatangani).
- **macOS**: buka Terminal, lalu `chmod +x cari-jurnal-*` dan `./cari-jurnal-...`. Bila diblokir Gatekeeper, buka *System Settings > Privacy & Security* lalu pilih *Open Anyway*.
- **Linux**: `chmod +x cari-jurnal-*` lalu `./cari-jurnal-...`.

Browser akan terbuka otomatis di `http://127.0.0.1:8787`.

### Dari kode sumber

Butuh [Go](https://go.dev/dl/) 1.26 atau lebih baru. Tidak perlu CGO atau compiler C.

```bash
git clone https://github.com/sodikinnaa/cari-jurnal.git
cd cari-jurnal
go run .
```

## Cara pakai

### Lewat browser

1. Jalankan aplikasi. Halaman Cari Jurnal terbuka di browser.
2. Isi **topik**, **jumlah artikel**, centang **jenis jurnal**, dan bila perlu **rentang tahun**.
3. Klik **Mulai cari**. Kemajuan dan catatan prosesnya tampil langsung.
4. Setelah selesai, klik **Unduh BibTeX** atau **Unduh RIS**. PDF open access sudah ada di folder `pdf`.

Tab **Pengaturan** menyimpan isian bawaan formulir, email untuk Crossref dan Unpaywall, kunci API, dan batas laju. Di sana juga ada tombol **Cek sekarang** untuk melihat sumber mana yang bisa dijangkau dari jaringanmu.

### Lewat terminal

```bash
# Cari 30 artikel SINTA 1-3 atau Scopus, terbit 2020 ke atas
./cari-jurnal artisan cari:jurnal --topik="analisis sentimen" --jumlah=30 --jenis=scopus,sinta1-3 --dari=2020

# Hanya open access
./cari-jurnal artisan cari:jurnal -t "machine learning pertanian" -n 10 --oa

# Hanya Scopus Q1 atau Q2 (perlu daftar SJR)
./cari-jurnal artisan cari:jurnal -t "deep learning" -n 10 --jenis=q1-2

# Impor daftar jurnal
./cari-jurnal artisan jurnal:impor --berkas=ext_list.xlsx --jenis=scopus
./cari-jurnal artisan jurnal:impor --berkas=scimagojr.csv --jenis=sjr
./cari-jurnal artisan jurnal:impor --berkas=sinta.csv --jenis=sinta

# Cek sumber mana yang bisa dijangkau dari jaringan ini
./cari-jurnal artisan cek:sumber
```

Saat menjalankan dari kode sumber, ganti `./cari-jurnal` dengan `go run .`.

Format `--jenis`: `scopus`, `sinta` (semua tingkat), `sinta2`, `sinta1-3`, `q1`, `q1-2`, atau gabungan dengan koma. Kalau ada kuartil, jurnal Scopus hanya diterima dari kuartil itu (`scopus,q1` sama dengan `q1`). Kosong berarti jenis bawaan di Pengaturan, atau jurnal SINTA atau Scopus apa pun. `--topik` dan `--jumlah` yang kosong juga memakai isian bawaan.

### Folder data

Semua data ada di satu folder, bawaannya `CariJurnal` di folder home (`C:\Users\<nama>\CariJurnal` di Windows). Ubah lewat variabel lingkungan `CARI_JURNAL_HOME`.

```
CariJurnal/
  .env              pengaturan (dibuat otomatis)
  settings.json     isian dari halaman Pengaturan (menggantikan .env)
  cari-jurnal.db    database SQLite: pencarian, artikel, daftar jurnal
  pdf/              PDF artikel open access
  ekspor/           hasil ekspor dari CLI (.bib, .ris)
  storage/logs/     log aplikasi
```

## Pengaturan

Paling mudah lewat tab **Pengaturan** di tampilan web; isiannya disimpan di `settings.json` dan menggantikan `.env`. Kunci API tidak pernah dikirim balik ke browser setelah disimpan. Bisa juga lewat `.env` di folder data. Semua isian opsional; tanpa diubah pun aplikasi sudah jalan dengan Crossref.

| Kunci | Bawaan | Keterangan |
| --- | --- | --- |
| `CROSSREF_MAILTO` | kosong | Email untuk polite pool Crossref dan untuk Unpaywall. Disarankan |
| `UNPAYWALL_EMAIL` | kosong | Email khusus Unpaywall bila beda dari `CROSSREF_MAILTO` |
| `GARUDA` | `true` | Cari juga di portal Garuda |
| `OPENALEX_API_KEY` | kosong | Kunci gratis dari [openalex.org/settings/api](https://openalex.org/settings/api) |
| `BRAVE_API_KEY` | kosong | Kunci Brave Search API untuk dorking |
| `SEARXNG_URL` | kosong | Alamat instance SearXNG sendiri, misalnya `http://localhost:8888` |
| `SINTA_ONLINE` | `true` | Cek akreditasi ISSN ke situs SINTA |
| `DOWNLOAD_PDF` | `true` | Unduh PDF open access |
| `MAX_REQUESTS` | `200` | Batas permintaan per pencarian |
| `PER_HOST_DELAY_MS` | `1000` | Jeda antar-permintaan ke situs yang sama |
| `APP_PORT` | `8787` | Port tampilan web |
| `OPEN_BROWSER` | `true` | Buka browser otomatis |
| `DEFAULT_TOPIC`, `DEFAULT_TARGET`, `DEFAULT_RANKS`, `DEFAULT_ONLY_OA` | kosong, `20`, kosong, `false` | Isian bawaan formulir pencarian dan CLI |

### Daftar jurnal Scopus dan SINTA

Verifikasi peringkat paling akurat bila daftar jurnal diimpor:

- **Scopus**: unduh *Scopus Source List* (berkas `.xlsx`) dari [halaman konten Scopus Elsevier](https://www.elsevier.com/products/scopus/content), lalu impor dengan jenis `scopus`. Jurnal berstatus *Inactive* dilewati otomatis.
- **Kuartil Scopus (SJR)**: buka [scimagojr.com/journalrank.php](https://www.scimagojr.com/journalrank.php) di browser, klik **Download data**, lalu impor berkas `.csv`-nya dengan jenis `sjr`. Kolom `SJR Best Quartile` dibaca sebagai Q1 sampai Q4, dan jurnalnya sekaligus tercatat sebagai Scopus. Unduh manual dari browser, karena situsnya menolak unduhan otomatis.
- **SINTA**: siapkan CSV atau XLSX dengan kolom nama jurnal, ISSN (`p-issn`, `e-issn`), dan peringkat (`sinta` atau `akreditasi`, isinya `S1` sampai `S6`). Contoh:

  ```csv
  nama,p-issn,e-issn,akreditasi
  Jurnal Contoh Informatika,1234-5678,2345-6789,S2
  ```

Tanpa daftar SINTA, aplikasi tetap mengecek ISSN ke situs SINTA satu per satu (bila `SINTA_ONLINE=true`) dan menyimpan hasilnya.

## Membangun (build)

```bash
make test     # jalankan semua uji
make build    # executable untuk sistem saat ini
make dist VERSION=v0.1.0   # executable untuk Windows, macOS, Linux (amd64 dan arm64) di folder dist/
```

### Uji end to end

`scripts/e2e.sh` menguji aplikasi penuh ke internet sungguhan: impor daftar jurnal SINTA dan SJR, pencarian lewat CLI ke Crossref (termasuk filter Scopus Q1), isi database, berkas BibTeX dan RIS, unduhan PDF open access, `cek:sumber`, lalu server web dan API-nya, termasuk menyimpan pengaturan dan memastikan kunci API tidak bocor ke browser. Uji per sumber ada di `pkg/jurnal/live_test.go`:

```bash
./scripts/e2e.sh                                   # aplikasi penuh
go test -tags live -v -run Live ./pkg/jurnal/      # tiap sumber data
```

Di GitHub, workflow **Uji end to end** menjalankan keduanya setiap push, pull request, atau lewat tombol *Run workflow* (bisa memilih topik dan jumlah). OpenAlex, Brave, dan Unpaywall ikut diuji bila secret `OPENALEX_API_KEY`, `BRAVE_API_KEY`, atau `CROSSREF_MAILTO` / `UNPAYWALL_EMAIL` diisi di *Settings > Secrets and variables > Actions*. SearXNG dijalankan sendiri di dalam runner. SINTA dan Garuda diuji di job terpisah yang tidak menggagalkan keseluruhan: dari server GitHub, SINTA menjawab 403 dan Garuda tidak menjawab, jadi keduanya perlu dicek dari jaringan Indonesia dengan `cek:sumber`.

Driver SQLite yang dipakai ([ncruces/go-sqlite3](https://github.com/ncruces/go-sqlite3)) murni Go, jadi cross-compile cukup dengan `GOOS` dan `GOARCH`.

Rilis otomatis: push tag `v*` (misalnya `git tag v0.1.0 && git push --tags`) dan GitHub Actions akan membangun semua executable lalu mengunggahnya ke Releases.

## Arsitektur

```
cari-jurnal/
  main.go                      titik masuk: migrasi otomatis, buka browser, jalankan server
  internal/datahome/           siapkan folder data dan .env sebelum Goravel membaca konfigurasi
  pkg/jurnal/                  MESIN PENCARI (Go murni, tanpa ketergantungan Goravel)
    engine.go                  rencana pencarian otonom dan aturan menerima artikel
    crossref.go, openalex.go   sumber API terbuka
    websearch.go               Brave, SearXNG, dan penyusun kueri dorking
    meta.go                    pembaca tag meta citation_* dari halaman artikel
    ranking.go                 indeks peringkat jurnal dan cek situs SINTA
    importer.go                impor daftar Scopus / SINTA (CSV, XLSX)
    normalize.go               normalisasi DOI, ISSN (dengan digit cek), judul; deduplikasi
    client.go                  klien HTTP: batas laju per host, robots.txt, coba ulang
    pdf.go                     unduh PDF open access
    export.go                  BibTeX dan RIS
  app/
    models/                    Search, Article, Journal (ORM Goravel)
    services/                  penyimpanan SQLite, penjalan pencarian di latar belakang
    http/controllers/          API JSON untuk tampilan web
    console/commands/          perintah CLI cari:jurnal dan jurnal:impor
  database/migrations/         tabel searches, articles, journals
  resources/ui/index.html      tampilan web (disematkan ke executable)
  routes/web.go                rute web dan API
  config/                      konfigurasi Goravel dan carijurnal.go
```

Mesin di `pkg/jurnal` sengaja dipisah dari Goravel supaya mudah diuji (`go test ./pkg/...` memakai server HTTP tiruan) dan bisa dipakai ulang di proyek lain.

### API lokal

| Metode | Jalur | Fungsi |
| --- | --- | --- |
| `GET` | `/api/searches` | Riwayat pencarian |
| `POST` | `/api/searches` | Pencarian baru (`topic`, `target`, `ranks`, `year_from`, `year_to`, `only_oa`) |
| `GET` | `/api/searches/{id}` | Detail pencarian dan artikelnya |
| `POST` | `/api/searches/{id}/cancel` | Hentikan pencarian |
| `GET` | `/api/searches/{id}/export/{bibtex\|ris}` | Unduh hasil |
| `GET` | `/api/journals/stats` | Jumlah jurnal di daftar lokal |
| `POST` | `/api/journals/import` | Impor daftar (`kind`, `file`) |
| `GET` | `/api/settings` | Pengaturan dan sumber yang aktif (kunci API disamarkan) |
| `PUT` | `/api/settings` | Simpan pengaturan (`null` mengembalikan ke `.env`) |
| `POST` | `/api/sources/check` | Cek sumber mana yang bisa dijangkau dari jaringan ini |

Server hanya mendengarkan `127.0.0.1`, jadi tidak bisa diakses dari komputer lain.

## Etika dan batasan

- Cari Jurnal **tidak** menembus paywall, tidak mengerjakan CAPTCHA, dan tidak memakai akun siapa pun. PDF hanya diunduh bila sumber menyatakan artikelnya open access (lisensi Creative Commons) dan berkasnya benar-benar PDF.
- `robots.txt` dihormati untuk setiap halaman web yang dibuka, dan laju permintaan dibatasi per situs.
- Peringkat SINTA dan Scopus bisa berubah. Data yang diimpor dan hasil cek SINTA adalah potret pada saat itu. **Selalu cek ulang peringkat jurnal di situs resminya** sebelum dipakai untuk keperluan resmi.
- Pengecekan situs SINTA membaca halaman publik karena SINTA belum menyediakan API. Bila tampilan SINTA berubah, polanya perlu disesuaikan (`pkg/jurnal/ranking.go`). Situs SINTA menolak akses dari server luar negeri (403), dan Garuda tidak menjawab dari server GitHub. Dari jaringan Indonesia keduanya mungkin bisa dipakai; jalankan `cek:sumber` untuk memastikan. Bila SINTA menolak, impor daftar jurnal SINTA supaya peringkat tetap terbaca.

## Peta jalan

- [x] Mesin pencari otonom bertahap (Crossref, OpenAlex, per jurnal, dorking web)
- [x] Verifikasi peringkat dari daftar impor dan situs SINTA
- [x] Ekspor BibTeX dan RIS, unduh PDF open access
- [x] Tampilan web lokal dan CLI
- [x] Build tunggal Windows, macOS, Linux
- [x] Sumber Garuda (garuda.kemdiktisaintek.go.id) untuk artikel Indonesia yang belum ber-DOI
- [x] Unpaywall dan halaman artikel untuk menemukan lebih banyak PDF open access legal
- [x] Penyaring kuartil Scopus (Q1 sampai Q4) dari daftar SJR
- [x] Halaman pengaturan di tampilan web
- [x] Perintah `cek:sumber` untuk melihat sumber yang bisa dijangkau
- [ ] Kueri lanjutan: sinonim dan variasi bahasa Indonesia / Inggris tanpa AI
- [ ] Penanda tangan kode untuk Windows dan macOS
- [ ] Uji coba pola halaman SINTA dan Garuda dari jaringan Indonesia

## Berkontribusi

Kontribusi sangat diterima. Baca [CONTRIBUTING.md](CONTRIBUTING.md) untuk cara menyiapkan lingkungan, menjalankan uji, dan mengirim pull request.

## Lisensi

[MIT](LICENSE) © 2026 sodikinnaa.

Cari Jurnal tidak berafiliasi dengan Kemdiktisaintek (SINTA, Garuda), Elsevier (Scopus), Crossref, OpenAlex, maupun Brave.
