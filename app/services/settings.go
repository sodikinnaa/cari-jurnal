package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/sodikinnaa/cari-jurnal/app/facades"
	"github.com/sodikinnaa/cari-jurnal/pkg/jurnal"
)

// Setting adalah satu pengaturan yang bisa diubah dari halaman Pengaturan.
// Nilai dari halaman itu disimpan di settings.json (folder data) dan
// mengalahkan nilai .env; kosongkan untuk kembali ke nilai .env.
type Setting struct {
	Key    string `json:"key"`
	Kind   string `json:"kind"` // text, secret, bool, int
	Label  string `json:"label"`
	Help   string `json:"help"`
	Group  string `json:"group"`
	Min    int    `json:"min,omitempty"`
	Max    int    `json:"max,omitempty"`
	Secret bool   `json:"secret,omitempty"`
}

// Settings adalah daftar pengaturan yang tampil di halaman Pengaturan.
var Settings = []Setting{
	{Key: "default_topic", Kind: "text", Group: "Pencarian bawaan", Label: "Topik bawaan", Help: "Terisi otomatis di formulir pencarian."},
	{Key: "default_target", Kind: "int", Group: "Pencarian bawaan", Label: "Jumlah artikel bawaan", Min: 1, Max: 500},
	{Key: "default_ranks", Kind: "text", Group: "Pencarian bawaan", Label: "Jenis jurnal bawaan", Help: "Misalnya scopus,sinta1-3 atau q1-2. Kosong = SINTA atau Scopus apa pun."},
	{Key: "default_only_oa", Kind: "bool", Group: "Pencarian bawaan", Label: "Hanya open access"},

	{Key: "crossref_mailto", Kind: "text", Group: "Sumber data", Label: "Email untuk Crossref dan Unpaywall", Help: "Gratis. Crossref memberi batas laju lebih longgar, dan Unpaywall butuh email untuk mencari PDF open access."},
	{Key: "garuda", Kind: "bool", Group: "Sumber data", Label: "Cari di Garuda", Help: "Portal artikel jurnal Indonesia dari Kemdiktisaintek. Gratis."},
	{Key: "openalex_api_key", Kind: "secret", Secret: true, Group: "Sumber data", Label: "Kunci API OpenAlex", Help: "Gratis tanpa kartu di openalex.org/settings/api (jatah USD 1 per hari)."},
	{Key: "searxng_url", Kind: "text", Group: "Sumber data", Label: "Alamat SearXNG", Help: "Mesin pencari gratis yang dipasang sendiri, untuk dorking. Contoh: http://localhost:8888"},
	{Key: "brave_api_key", Kind: "secret", Secret: true, Group: "Sumber data", Label: "Kunci Brave Search API", Help: "Opsional. Pendaftarannya butuh kartu kredit; ada kredit USD 5 per bulan."},

	{Key: "sinta_online", Kind: "bool", Group: "Verifikasi dan unduhan", Label: "Cek akreditasi ke situs SINTA", Help: "Untuk ISSN yang belum ada di daftar lokal. Situs SINTA kadang menolak akses otomatis; impor daftar jurnal lebih andal."},
	{Key: "download_pdf", Kind: "bool", Group: "Verifikasi dan unduhan", Label: "Unduh PDF open access"},

	{Key: "max_requests", Kind: "int", Group: "Batas", Label: "Batas permintaan per pencarian", Min: 20, Max: 5000},
	{Key: "per_host_delay_ms", Kind: "int", Group: "Batas", Label: "Jeda per situs (milidetik)", Help: "Minimal 500 supaya tidak membebani situs sumber.", Min: 500, Max: 60000},
}

var (
	settingsMu    sync.RWMutex
	settingsCache map[string]any
)

func settingsPath() string { return filepath.Join(DataDir(), "settings.json") }

func settingDef(key string) (Setting, bool) {
	for _, s := range Settings {
		if s.Key == key {
			return s, true
		}
	}
	return Setting{}, false
}

func loadSettings() map[string]any {
	settingsMu.RLock()
	if settingsCache != nil {
		defer settingsMu.RUnlock()
		return settingsCache
	}
	settingsMu.RUnlock()
	settingsMu.Lock()
	defer settingsMu.Unlock()
	m := map[string]any{}
	if data, err := os.ReadFile(settingsPath()); err == nil {
		_ = json.Unmarshal(data, &m)
	}
	settingsCache = m
	return m
}

// SettingValue mengembalikan nilai pengaturan: settings.json lebih dulu,
// lalu konfigurasi .env (carijurnal.<key>).
func SettingValue(key string) any {
	if v, ok := loadSettings()[key]; ok {
		return v
	}
	return facades.Config().Get("carijurnal." + key)
}

func SettingString(key string) string {
	v := SettingValue(key)
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

func SettingBool(key string, def bool) bool {
	switch v := SettingValue(key).(type) {
	case bool:
		return v
	case string:
		if b, err := strconv.ParseBool(strings.TrimSpace(v)); err == nil {
			return b
		}
	}
	return def
}

func SettingInt(key string, def int) int {
	switch v := SettingValue(key).(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return def
}

// UpdateSettings menyimpan perubahan dari halaman Pengaturan. Nilai null
// menghapus isian (kembali ke .env). Kunci rahasia yang dikirim kosong
// dibiarkan seperti semula.
func UpdateSettings(changes map[string]any) error {
	current := loadSettings()
	next := map[string]any{}
	for k, v := range current {
		next[k] = v
	}
	for key, raw := range changes {
		def, ok := settingDef(key)
		if !ok {
			return fmt.Errorf("pengaturan tidak dikenal: %s", key)
		}
		if raw == nil {
			delete(next, key)
			continue
		}
		switch def.Kind {
		case "text", "secret":
			s, ok := raw.(string)
			if !ok {
				return fmt.Errorf("%s harus berupa teks", def.Label)
			}
			s = strings.TrimSpace(s)
			if def.Secret && s == "" {
				continue
			}
			if key == "default_ranks" && s != "" {
				if _, err := jurnal.ParseRankFilter(s); err != nil {
					return fmt.Errorf("%s: %v", def.Label, err)
				}
			}
			if key == "searxng_url" && s != "" && !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
				return fmt.Errorf("%s harus diawali http:// atau https://", def.Label)
			}
			next[key] = s
		case "bool":
			b, ok := raw.(bool)
			if !ok {
				return fmt.Errorf("%s harus ya atau tidak", def.Label)
			}
			next[key] = b
		case "int":
			f, ok := raw.(float64)
			if !ok {
				return fmt.Errorf("%s harus berupa angka", def.Label)
			}
			n := int(f)
			if (def.Min != 0 && n < def.Min) || (def.Max != 0 && n > def.Max) {
				return fmt.Errorf("%s harus %d sampai %d", def.Label, def.Min, def.Max)
			}
			next[key] = n
		}
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	tmp := settingsPath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, settingsPath()); err != nil {
		return err
	}
	settingsMu.Lock()
	settingsCache = nil
	settingsMu.Unlock()
	return nil
}

// SettingsView menyiapkan pengaturan untuk ditampilkan: kunci rahasia tidak
// pernah dikirim ke browser, hanya keterangan sudah diisi atau belum.
func SettingsView() map[string]any {
	values := map[string]any{}
	for _, s := range Settings {
		v := SettingValue(s.Key)
		if s.Secret {
			values[s.Key] = ""
			values[s.Key+"_set"] = SettingString(s.Key) != ""
			continue
		}
		switch s.Kind {
		case "bool":
			values[s.Key] = SettingBool(s.Key, false)
		case "int":
			values[s.Key] = SettingInt(s.Key, 0)
		default:
			if v == nil {
				v = ""
			}
			values[s.Key] = fmt.Sprint(v)
		}
	}
	return values
}
