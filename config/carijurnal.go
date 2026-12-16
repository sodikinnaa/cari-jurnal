package config

import (
	"github.com/sodikinnaa/cari-jurnal/app/facades"
)

func init() {
	config := facades.Config()
	config.Add("carijurnal", map[string]any{
		// Email untuk "polite pool" Crossref (disarankan, membuat batas laju lebih longgar).
		"crossref_mailto": config.Env("CROSSREF_MAILTO", ""),
		// Alamat API Crossref (ganti hanya untuk mirror atau pengujian).
		"crossref_api_url": config.Env("CROSSREF_API_URL", "https://api.crossref.org"),
		// Kunci API OpenAlex (gratis di https://openalex.org/settings/api). Kosong = OpenAlex dilewati.
		"openalex_api_key": config.Env("OPENALEX_API_KEY", ""),
		// Kunci Brave Search API untuk dorking. Kosong = dilewati.
		"brave_api_key": config.Env("BRAVE_API_KEY", ""),
		// Alamat instance SearXNG milik sendiri, misalnya http://localhost:8888. Kosong = dilewati.
		"searxng_url": config.Env("SEARXNG_URL", ""),
		// Cek akreditasi ke situs SINTA untuk ISSN yang belum ada di daftar lokal.
		"sinta_online": config.Env("SINTA_ONLINE", true),
		// Unduh PDF artikel open access ke folder pdf/.
		"download_pdf": config.Env("DOWNLOAD_PDF", true),
		// Batas permintaan per pencarian supaya tidak membebani sumber data.
		"max_requests": config.Env("MAX_REQUESTS", 200),
		// Jeda minimum antar-permintaan ke host yang sama (milidetik).
		"per_host_delay_ms": config.Env("PER_HOST_DELAY_MS", 1000),
		// Cari juga di Garuda (garuda.kemdiktisaintek.go.id).
		"garuda": config.Env("GARUDA", true),
		// Alamat Garuda dan API Unpaywall (ganti hanya untuk mirror atau pengujian).
		"garuda_url":        config.Env("GARUDA_URL", "https://garuda.kemdiktisaintek.go.id"),
		"unpaywall_api_url": config.Env("UNPAYWALL_API_URL", "https://api.unpaywall.org"),
		// Email untuk Unpaywall (mencari PDF open access legal). Kosong = pakai CROSSREF_MAILTO.
		"unpaywall_email": config.Env("UNPAYWALL_EMAIL", ""),
		// Isian bawaan formulir pencarian (bisa juga diubah di halaman Pengaturan).
		"default_topic":   config.Env("DEFAULT_TOPIC", ""),
		"default_target":  config.Env("DEFAULT_TARGET", 20),
		"default_ranks":   config.Env("DEFAULT_RANKS", ""),
		"default_only_oa": config.Env("DEFAULT_ONLY_OA", false),
		// Buka browser otomatis saat aplikasi dijalankan.
		"open_browser": config.Env("OPEN_BROWSER", true),
	})
}
