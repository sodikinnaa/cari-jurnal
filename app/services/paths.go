package services

import (
	"path/filepath"

	"github.com/sodikinnaa/cari-jurnal/app/facades"

	"github.com/sodikinnaa/cari-jurnal/internal/datahome"
)

// DataDir adalah folder data Cari Jurnal (lihat internal/datahome).
func DataDir() string { return datahome.Dir() }

// PDFDir folder tempat PDF open access disimpan.
func PDFDir() string { return filepath.Join(DataDir(), "pdf") }

// ExportDir folder tempat berkas ekspor (BibTeX/RIS) dari CLI disimpan.
func ExportDir() string { return filepath.Join(DataDir(), "ekspor") }

// EnsureDatabase menyiapkan tabel database. Perintah CLI memanggilnya karena
// bisa dipakai sebelum aplikasi web pernah dibuka (yang memigrasi otomatis).
func EnsureDatabase() error {
	return facades.Artisan().Call("migrate")
}
