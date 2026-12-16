package jurnal

import (
	"context"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// JournalInfo adalah data peringkat satu jurnal.
type JournalInfo struct {
	ISSN   string `json:"issn"`
	Name   string `json:"name"`
	Sinta  int    `json:"sinta"`
	Scopus bool   `json:"scopus"`
	// Quartile: kuartil terbaik SCImago (1-4), 0 bila belum diketahui.
	Quartile int `json:"quartile"`
	// Origin mencatat asal data: "scopus-list", "sinta-list", "sinta-web".
	Origin string `json:"origin"`
}

// JournalIndex menyimpan peringkat jurnal per ISSN.
type JournalIndex interface {
	// Lookup mencari peringkat berdasarkan salah satu ISSN.
	Lookup(ctx context.Context, issns []string) (JournalInfo, bool)
	// Remember menyimpan hasil verifikasi online supaya tidak dicek ulang.
	Remember(ctx context.Context, info JournalInfo) error
	// Journals mengembalikan jurnal yang cocok dengan filter, untuk strategi
	// "cari per jurnal": hanya jurnal yang namanya memuat kata dari topik.
	// Boleh mengembalikan nil bila tidak didukung.
	Journals(ctx context.Context, f RankFilter, topic string, limit int) ([]JournalInfo, error)
}

// MemoryIndex adalah JournalIndex di memori (dipakai untuk uji dan CLI).
type MemoryIndex struct {
	mu   sync.RWMutex
	data map[string]JournalInfo
}

func NewMemoryIndex(list ...JournalInfo) *MemoryIndex {
	m := &MemoryIndex{data: map[string]JournalInfo{}}
	for _, j := range list {
		_ = m.Remember(context.Background(), j)
	}
	return m
}

func (m *MemoryIndex) Lookup(_ context.Context, issns []string) (JournalInfo, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var merged JournalInfo
	found := false
	for _, i := range NormalizeISSNs(issns) {
		if j, ok := m.data[i]; ok {
			merged = MergeJournal(merged, j)
			found = true
		}
	}
	return merged, found
}

func (m *MemoryIndex) Remember(_ context.Context, info JournalInfo) error {
	issn := NormalizeISSN(info.ISSN)
	if issn == "" {
		return nil
	}
	info.ISSN = issn
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[issn] = MergeJournal(m.data[issn], info)
	return nil
}

func (m *MemoryIndex) Journals(_ context.Context, f RankFilter, topic string, limit int) ([]JournalInfo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var match []JournalInfo
	for _, j := range m.data {
		if f.Accepts(j.Rank()) && NameMatchesTopic(j.Name, topic) {
			match = append(match, j)
		}
	}
	sort.Slice(match, func(a, b int) bool { return match[a].ISSN < match[b].ISSN })
	out := match
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// TopicWords memecah topik menjadi kata bermakna (minimal 4 huruf).
func TopicWords(topic string) []string {
	var out []string
	for _, w := range strings.Fields(TitleKey(topic)) {
		if len([]rune(w)) >= 4 {
			out = append(out, w)
		}
	}
	return out
}

// NameMatchesTopic bernilai true bila nama jurnal memuat salah satu kata topik.
func NameMatchesTopic(name, topic string) bool {
	n := " " + TitleKey(name) + " "
	for _, w := range TopicWords(topic) {
		if strings.Contains(n, w) {
			return true
		}
	}
	return false
}

// Rank mengubah data jurnal menjadi peringkat artikel.
func (j JournalInfo) Rank() Rank { return Rank{Sinta: j.Sinta, Scopus: j.Scopus, Quartile: j.Quartile} }

// MergeJournal menggabungkan dua catatan jurnal yang sama.
func MergeJournal(a, b JournalInfo) JournalInfo {
	if a.ISSN == "" {
		a.ISSN = b.ISSN
	}
	if a.Name == "" {
		a.Name = b.Name
	}
	if b.Sinta > 0 {
		a.Sinta = b.Sinta
	}
	a.Scopus = a.Scopus || b.Scopus
	if b.Quartile > 0 {
		a.Quartile = b.Quartile
	}
	if a.Origin == "" {
		a.Origin = b.Origin
	} else if b.Origin != "" && !strings.Contains(a.Origin, b.Origin) {
		a.Origin += "," + b.Origin
	}
	return a
}

// Verifier menentukan peringkat jurnal suatu artikel.
type Verifier struct {
	Index JournalIndex
	// Sinta, bila diisi, dipakai untuk mengecek ISSN yang belum ada di indeks.
	Sinta *SintaWeb
	// OnWarn menerima pesan bila situs SINTA tidak bisa dipakai.
	OnWarn func(string)
	mu     sync.Mutex
	miss   map[string]bool
	down   bool
}

// Verify mengisi peringkat artikel. Urutan: indeks lokal (daftar Scopus dan
// SINTA yang diimpor), lalu situs SINTA bila diaktifkan.
func (v *Verifier) Verify(ctx context.Context, a *Article) {
	if v.Index != nil {
		if j, ok := v.Index.Lookup(ctx, a.ISSN); ok {
			a.Rank = j.Rank()
			if a.Rank.Sinta > 0 || v.Sinta == nil {
				return
			}
		}
	}
	if v.Sinta == nil {
		return
	}
	for _, issn := range a.ISSN {
		v.mu.Lock()
		if v.miss == nil {
			v.miss = map[string]bool{}
		}
		skip := v.miss[issn] || v.down
		v.mu.Unlock()
		if skip {
			continue
		}
		level, name, err := v.Sinta.Lookup(ctx, issn)
		if err != nil {
			if Blocked(err) {
				// Situs SINTA menolak akses otomatis dari jaringan ini.
				// Hentikan pengecekan online untuk sisa pencarian.
				v.mu.Lock()
				first := !v.down
				v.down = true
				v.mu.Unlock()
				if first && v.OnWarn != nil {
					v.OnWarn("Situs SINTA menolak akses otomatis (" + err.Error() + "). Pengecekan online dihentikan; impor daftar jurnal SINTA supaya peringkat tetap terbaca.")
				}
				return
			}
			continue
		}
		info := JournalInfo{ISSN: issn, Name: name, Sinta: level, Origin: "sinta-web"}
		if v.Index != nil {
			_ = v.Index.Remember(ctx, info)
		}
		if level > 0 {
			a.Rank.Sinta = level
			return
		}
		v.mu.Lock()
		v.miss[issn] = true
		v.mu.Unlock()
	}
}

// SintaWeb mengecek akreditasi jurnal di situs SINTA berdasarkan ISSN.
//
// SINTA tidak menyediakan API publik, jadi pengecekan ini membaca halaman
// pencarian jurnal (robots.txt dihormati, laju dibatasi, hasil disimpan
// supaya tiap ISSN cukup dicek sekali). Bersifat eksperimental: bila
// tampilan situs SINTA berubah, pola di sini perlu disesuaikan.
type SintaWeb struct {
	Client  *Client
	BaseURL string
}

var (
	sintaLevelPattern = regexp.MustCompile(`(?i)\bS([1-6])\s*Accredited\b|\bSinta\s*([1-6])\b`)
	sintaNamePattern  = regexp.MustCompile(`(?is)<div class="affil-name[^"]*">\s*<a[^>]*>(.*?)</a>`)
)

// Lookup mengembalikan tingkat SINTA (0 bila tidak ditemukan) dan nama jurnal.
func (s *SintaWeb) Lookup(ctx context.Context, issn string) (int, string, error) {
	base := s.BaseURL
	if base == "" {
		base = "https://sinta.kemdiktisaintek.go.id"
	}
	body, err := s.Client.GetPage(ctx, strings.TrimRight(base, "/")+"/journals?q="+issn)
	if err != nil {
		return 0, "", err
	}
	level, name := parseSintaSearch(string(body), issn)
	return level, name, nil
}

// parseSintaSearch membaca halaman hasil pencarian jurnal SINTA. Hanya
// dianggap cocok bila ISSN yang dicari memang tercantum di halaman.
func parseSintaSearch(page, issn string) (int, string) {
	compact := strings.ReplaceAll(issn, "-", "")
	if !strings.Contains(page, issn) && !strings.Contains(page, compact) {
		return 0, ""
	}
	name := ""
	if m := sintaNamePattern.FindStringSubmatch(page); m != nil {
		name = stripTags(m[1])
	}
	for _, m := range sintaLevelPattern.FindAllStringSubmatch(page, -1) {
		for _, g := range m[1:] {
			if g != "" {
				n, _ := strconv.Atoi(g)
				return n, name
			}
		}
	}
	return 0, name
}
