# Data uji end to end

`sinta.csv` adalah daftar jurnal kecil untuk uji end to end (`scripts/e2e.sh`). Isinya hanya data uji, bukan sumber peringkat resmi: tingkat SINTA di sini tidak dicek ulang dan bisa berbeda dari situs SINTA.

`sjr.csv` meniru format unduhan SCImago Journal Rank (pemisah titik koma, kolom `Issn` dan `SJR Best Quartile`) untuk menguji impor kuartil dan filter Q1-Q4. Isinya juga hanya data uji.
