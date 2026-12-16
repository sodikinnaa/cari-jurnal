// Package datahome menyiapkan folder data pemakai SEBELUM Goravel membaca
// konfigurasi. Paket ini diimpor oleh paket config, jadi init() di sini
// selalu berjalan lebih dulu: membuat folder, pindah ke sana, dan membuat
// berkas .env bawaan. Hasilnya, executable bisa dijalankan dari mana saja.
package datahome

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/goravel/framework/foundation" // pastikan init foundation berjalan lebih dulu
	"github.com/goravel/framework/support"
)

// Dir adalah folder data Cari Jurnal (database, PDF, ekspor, log, .env).
// Bisa diatur lewat variabel lingkungan CARI_JURNAL_HOME; bawaannya
// folder "CariJurnal" di folder home pemakai.
func Dir() string {
	if d := os.Getenv("CARI_JURNAL_HOME"); d != "" {
		if abs, err := filepath.Abs(d); err == nil {
			return abs
		}
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "CariJurnal"
	}
	return filepath.Join(home, "CariJurnal")
}

// StartDir adalah folder kerja saat program dijalankan, sebelum pindah ke
// folder data. Dipakai untuk membaca path relatif dari perintah CLI.
var StartDir string

// Resolve mengubah path relatif (dari sudut folder kerja awal) menjadi absolut.
func Resolve(path string) string {
	if path == "" || filepath.IsAbs(path) || StartDir == "" {
		return path
	}
	return filepath.Join(StartDir, path)
}

func init() {
	// Saat uji (go test) jangan pindah folder.
	if support.RuntimeMode == support.RuntimeTest {
		return
	}
	StartDir, _ = os.Getwd()
	dir := Dir()
	for _, d := range []string{dir, filepath.Join(dir, "pdf"), filepath.Join(dir, "storage", "logs")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "tidak bisa membuat folder data:", err)
			os.Exit(1)
		}
	}
	if err := os.Chdir(dir); err != nil {
		fmt.Fprintln(os.Stderr, "tidak bisa membuka folder data:", err)
		os.Exit(1)
	}
	support.RootPath = dir
	ensureEnv()
}

// ensureEnv membuat berkas .env berisi pengaturan bawaan bila belum ada,
// supaya pemakai tinggal mengisi kunci API opsional di sana.
func ensureEnv() {
	if _, err := os.Stat(".env"); err == nil {
		return
	}
	raw := make([]byte, 24)
	_, _ = rand.Read(raw)
	key := base64.RawURLEncoding.EncodeToString(raw) // 32 karakter
	env := strings.Join([]string{
		`APP_NAME="Cari Jurnal"`,
		"APP_ENV=production",
		"APP_KEY=" + key,
		"APP_DEBUG=false",
		"APP_HOST=127.0.0.1",
		"APP_PORT=8787",
		"",
		"DB_CONNECTION=sqlite",
		"DB_DATABASE=cari-jurnal.db",
		"",
		"# Email untuk polite pool Crossref (disarankan)",
		"CROSSREF_MAILTO=",
		"# Kunci API OpenAlex gratis: https://openalex.org/settings/api",
		"OPENALEX_API_KEY=",
		"# Dorking lewat Brave Search API: https://brave.com/search/api/",
		"BRAVE_API_KEY=",
		"# Dorking lewat instance SearXNG milik sendiri, misalnya http://localhost:8888",
		"SEARXNG_URL=",
		"SINTA_ONLINE=true",
		"DOWNLOAD_PDF=true",
		"MAX_REQUESTS=200",
		"PER_HOST_DELAY_MS=1000",
		"OPEN_BROWSER=true",
		"",
	}, "\n")
	_ = os.WriteFile(".env", []byte(env), 0o600)
}
