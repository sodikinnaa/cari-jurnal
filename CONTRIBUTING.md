# Berkontribusi ke Cari Jurnal

Terima kasih sudah mau membantu. Panduan singkat berikut membuat kontribusimu mudah diterima.

## Menyiapkan lingkungan

1. Pasang [Go](https://go.dev/dl/) 1.26 atau lebih baru.
2. Fork lalu clone repo ini.
3. Jalankan:

   ```bash
   go run .        # tampilan web di http://127.0.0.1:8787
   make test       # semua uji
   ```

   Supaya data uji tidak bercampur dengan data pribadimu, pakai folder data terpisah:

   ```bash
   CARI_JURNAL_HOME=./tmp/data OPEN_BROWSER=false go run .
   ```

## Di mana mengubah apa

- **Menambah sumber data**: buat tipe baru yang memenuhi `jurnal.Source` (API) atau `jurnal.WebSearcher` (mesin pencari web) di `pkg/jurnal/`, lalu daftarkan di `app/services/runner.go`.
- **Mengubah strategi pencarian**: `pkg/jurnal/engine.go`, fungsi `Run`.
- **Verifikasi peringkat**: `pkg/jurnal/ranking.go` dan `pkg/jurnal/importer.go`.
- **Tampilan web**: `resources/ui/index.html` (HTML, CSS, dan JavaScript tanpa build).
- **API dan penyimpanan**: `app/http/controllers/`, `app/services/`, `database/migrations/`.

## Aturan

- Tetap **tanpa AI**: setiap keputusan mesin harus bisa dijelaskan dan dilacak.
- Hormati sumber data: pakai `jurnal.Client` (batas laju dan `robots.txt`), jangan menembus paywall atau CAPTCHA, dan jangan menggores layanan yang melarangnya.
- Tambahkan uji untuk perilaku baru. Uji di `pkg/jurnal` memakai `httptest`, jangan memanggil internet sungguhan.
- Jalankan `gofmt`, `go vet ./...`, dan `go test ./...` sebelum mengirim pull request.
- Tulis pesan commit dan deskripsi pull request yang jelas: apa yang berubah dan kenapa.

## Melaporkan masalah

Buka issue dengan: versi aplikasi, sistem operasi, topik dan pengaturan pencarian, apa yang diharapkan, apa yang terjadi, dan isi catatan proses dari tampilan web (hapus kunci API bila ada).
