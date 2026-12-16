# Cari Jurnal

Aplikasi desktop open source untuk **mencari artikel dari jurnal terindeks SINTA dan Scopus secara otomatis**. Kamu cukup mengisi topik, jumlah artikel, dan jenis jurnal yang diinginkan. Mesin Cari Jurnal lalu mencari sendiri, mengecek peringkat jurnalnya, membuang duplikat, dan terus mencari dengan cara lain sampai jumlahnya terpenuhi.

Tanpa AI. Semua langkahnya bisa dilacak: dari mana artikel ditemukan, kenapa diterima, dan dari mana peringkat jurnalnya diketahui.

Dibuat dengan [Goravel](https://www.goravel.dev) (framework Go bergaya Laravel). Hasilnya satu berkas executable untuk Windows, macOS, dan Linux, dengan tampilan yang dibuka di browser. Semua data tersimpan di laptopmu sendiri.

> Status: **tahap awal (v0.1)**. Mesin inti, tampilan web, CLI, ekspor, dan unduh PDF sudah jalan dan teruji. Beberapa bagian masih eksperimental, lihat [Peta jalan](#peta-jalan).

## Masalah yang diselesaikan

Mahasiswa, dosen, dan peneliti di Indonesia sering diminta memakai referensi dari jurnal **terakreditasi SINTA** atau **terindeks Scopus**. Mencarinya manual itu melelahkan: cari di Google Scholar, buka satu per satu, cek ISSN jurnalnya di situs SINTA atau daftar Scopus, catat sitasinya, unduh PDF-nya, lalu ulangi sampai jumlahnya cukup.

Cari Jurnal mengerjakan semua itu sekaligus dan menyimpan hasilnya dalam format yang bisa langsung dimasukkan ke Mendeley, Zotero, atau EndNote.

## Fitur

- **Pencarian otonom**: isi topik, jumlah artikel (1 sampai 500), jenis jurnal (Scopus, SINTA 1 sampai 6), rentang tahun, dan pilihan hanya open access. Mesin berhenti sendiri saat jumlahnya tercapai.
- **Banyak sumber, bertahap**: API terbuka Crossref dan OpenAlex, pencarian per jurnal yang cocok dengan topik, lalu "dorking" lewat mesin pencari web bila hasil belum cukup.
- **Verifikasi peringkat**: dari daftar Scopus dan SINTA yang kamu impor, ditambah pengecekan ke situs SINTA per ISSN (hasilnya disimpan supaya tiap ISSN cukup dicek sekali).
- **Tanpa duplikat**: berdasarkan DOI dan judul yang dinormalkan.
- **Ekspor BibTeX dan RIS** untuk Mendeley, Zotero, EndNote, dan LaTeX.
- **Unduh PDF otomatis** untuk artikel open access ke satu folder. Artikel berbayar cukup dicatat tautannya.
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
  | 4. Dorking web (Brave / SearXNG) -> baca tag meta halaman    |
  | 5. Crossref diperluas (halaman lebih dalam)                  |
  +--------------------------------------------------------------+
                               |  untuk tiap kandidat
                               v
     buang duplikat (DOI / judul) -> cek tahun & open access
       -> cek peringkat jurnal lewat ISSN -> cocok dengan filter?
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
| [OpenAlex](https://developers.openalex.org) | Kunci API gratis | Pencarian tambahan dan tautan PDF open access |
| [Brave Search API](https://brave.com/search/api/) | Ada kredit gratis bulanan | Dorking (`site:`, `inurl:`, `filetype:`) |
| [SearXNG](https://docs.searxng.org) | Gratis, dipasang sendiri | Dorking lewat banyak mesin pencari sekaligus |
| [SINTA](https://sinta.kemdiktisaintek.go.id) | Gratis | Cek akreditasi per ISSN (eksperimental) |
| [Scopus Source List](https://www.elsevier.com/products/scopus/content) | Gratis, unduh manual | Daftar jurnal Scopus yang diimpor |

Hanya Crossref yang wajib. Sumber lain aktif bila diatur di `.env`.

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

### Lewat terminal

```bash
# Cari 30 artikel SINTA 1-3 atau Scopus, terbit 2020 ke atas
./cari-jurnal artisan cari:jurnal --topik="analisis sentimen" --jumlah=30 --jenis=scopus,sinta1-3 --dari=2020

# Hanya open access
./cari-jurnal artisan cari:jurnal -t "machine learning pertanian" -n 10 --oa

# Impor daftar jurnal
./cari-jurnal artisan jurnal:impor --berkas=ext_list.xlsx --jenis=scopus
./cari-jurnal artisan jurnal:impor --berkas=sinta.csv --jenis=sinta
```

Saat menjalankan dari kode sumber, ganti `./cari-jurnal` dengan `go run .`.

Format `--jenis`: `scopus`, `sinta` (semua tingkat), `sinta2`, `sinta1-3`, atau gabungan dengan koma. Kosong berarti jurnal SINTA atau Scopus apa pun.

### Folder data

Semua data ada di satu folder, bawaannya `CariJurnal` di folder home (`C:\Users\<nama>\CariJurnal` di Windows). Ubah lewat variabel lingkungan `CARI_JURNAL_HOME`.

```
CariJurnal/
  .env              pengaturan (dibuat otomatis)
  cari-jurnal.db    database SQLite: pencarian, artikel, daftar jurnal
  pdf/              PDF artikel open access
  ekspor/           hasil ekspor dari CLI (.bib, .ris)
  storage/logs/     log aplikasi
```

## Pengaturan

Buka `.env` di folder data. Semua isian opsional; tanpa diubah pun aplikasi sudah jalan dengan Crossref.

| Kunci | Bawaan | Keterangan |
| --- | --- | --- |
| `CROSSREF_MAILTO` | kosong | Email untuk polite pool Crossref. Disarankan |
| `OPENALEX_API_KEY` | kosong | Kunci gratis dari [openalex.org/settings/api](https://openalex.org/settings/api) |
| `BRAVE_API_KEY` | kosong | Kunci Brave Search API untuk dorking |
| `SEARXNG_URL` | kosong | Alamat instance SearXNG sendiri, misalnya `http://localhost:8888` |
| `SINTA_ONLINE` | `true` | Cek akreditasi ISSN ke situs SINTA |
| `DOWNLOAD_PDF` | `true` | Unduh PDF open access |
| `MAX_REQUESTS` | `200` | Batas permintaan per pencarian |
| `PER_HOST_DELAY_MS` | `1000` | Jeda antar-permintaan ke situs yang sama |
| `APP_PORT` | `8787` | Port tampilan web |
| `OPEN_BROWSER` | `true` | Buka browser otomatis |

### Daftar jurnal Scopus dan SINTA

Verifikasi peringkat paling akurat bila daftar jurnal diimpor:

- **Scopus**: unduh *Scopus Source List* (berkas `.xlsx`) dari [halaman konten Scopus Elsevier](https://www.elsevier.com/products/scopus/content), lalu impor dengan jenis `scopus`. Jurnal berstatus *Inactive* dilewati otomatis.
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

`scripts/e2e.sh` menguji aplikasi penuh ke internet sungguhan: impor daftar jurnal, pencarian lewat CLI ke Crossref, isi database, berkas BibTeX dan RIS, unduhan PDF open access, lalu server web dan API-nya. Uji per sumber ada di `pkg/jurnal/live_test.go`:

```bash
./scripts/e2e.sh                                   # aplikasi penuh
go test -tags live -v -run Live ./pkg/jurnal/      # tiap sumber data
```

Di GitHub, workflow **Uji end to end** menjalankan keduanya setiap push, pull request, atau lewat tombol *Run workflow* (bisa memilih topik dan jumlah). OpenAlex, Brave, dan SearXNG ikut diuji bila secret `OPENALEX_API_KEY`, `BRAVE_API_KEY`, atau `SEARXNG_URL` diisi di *Settings > Secrets and variables > Actions*. Pengecekan halaman SINTA berjalan sebagai uji terpisah yang tidak menggagalkan keseluruhan, karena situsnya bisa berubah.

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
| `GET` | `/api/settings` | Sumber yang aktif |

Server hanya mendengarkan `127.0.0.1`, jadi tidak bisa diakses dari komputer lain.

## Etika dan batasan

- Cari Jurnal **tidak** menembus paywall, tidak mengerjakan CAPTCHA, dan tidak memakai akun siapa pun. PDF hanya diunduh bila sumber menyatakan artikelnya open access (lisensi Creative Commons) dan berkasnya benar-benar PDF.
- `robots.txt` dihormati untuk setiap halaman web yang dibuka, dan laju permintaan dibatasi per situs.
- Peringkat SINTA dan Scopus bisa berubah. Data yang diimpor dan hasil cek SINTA adalah potret pada saat itu. **Selalu cek ulang peringkat jurnal di situs resminya** sebelum dipakai untuk keperluan resmi.
- Pengecekan situs SINTA membaca halaman publik karena SINTA belum menyediakan API. Bila tampilan SINTA berubah, polanya perlu disesuaikan (`pkg/jurnal/ranking.go`).

## Peta jalan

- [x] Mesin pencari otonom bertahap (Crossref, OpenAlex, per jurnal, dorking web)
- [x] Verifikasi peringkat dari daftar impor dan situs SINTA
- [x] Ekspor BibTeX dan RIS, unduh PDF open access
- [x] Tampilan web lokal dan CLI
- [x] Build tunggal Windows, macOS, Linux
- [ ] Sumber Garuda (garuda.kemdiktisaintek.go.id) untuk artikel Indonesia yang belum ber-DOI
- [ ] Unpaywall untuk menemukan lebih banyak PDF open access legal
- [ ] Kueri lanjutan: sinonim dan variasi bahasa Indonesia / Inggris tanpa AI
- [ ] Penyaring kuartil Scopus (Q1 sampai Q4)
- [ ] Halaman pengaturan di tampilan web (saat ini lewat `.env`)
- [ ] Penanda tangan kode untuk Windows dan macOS
- [ ] Uji coba langsung ke situs SINTA dan penyesuaian polanya

## Berkontribusi

Kontribusi sangat diterima. Baca [CONTRIBUTING.md](CONTRIBUTING.md) untuk cara menyiapkan lingkungan, menjalankan uji, dan mengirim pull request.

## Lisensi

[MIT](LICENSE) © 2026 sodikinnaa.

Cari Jurnal tidak berafiliasi dengan Kemdiktisaintek (SINTA, Garuda), Elsevier (Scopus), Crossref, OpenAlex, maupun Brave.
