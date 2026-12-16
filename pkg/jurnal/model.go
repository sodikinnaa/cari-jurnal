// Package jurnal berisi mesin pencari artikel jurnal Cari Jurnal.
//
// Paket ini sengaja tidak bergantung pada Goravel supaya mudah diuji dan
// bisa dipakai ulang (misalnya dari CLI). Lapisan Goravel di folder app/
// hanya menyimpan hasil ke database dan menampilkannya di browser.
package jurnal

import (
	"fmt"
	"strings"
)

// Article adalah satu artikel jurnal yang ditemukan mesin.
type Article struct {
	DOI       string   `json:"doi"`
	Title     string   `json:"title"`
	Authors   []string `json:"authors"`
	Year      int      `json:"year"`
	Journal   string   `json:"journal"`
	ISSN      []string `json:"issn"`
	Publisher string   `json:"publisher"`
	Volume    string   `json:"volume"`
	Issue     string   `json:"issue"`
	Pages     string   `json:"pages"`
	Abstract  string   `json:"abstract"`
	URL       string   `json:"url"`
	// PDFURL hanya diisi bila sumber menyatakan artikel open access.
	PDFURL string `json:"pdf_url"`
	// IsOA bernilai true bila sumber menyatakan artikel open access.
	IsOA bool `json:"is_oa"`
	// Source adalah nama sumber yang menemukan artikel (crossref, openalex, web, ...).
	Source string `json:"source"`
	// Rank diisi verifikator, misalnya "SINTA 2" atau "Scopus".
	Rank Rank `json:"rank"`
}

// Key adalah kunci deduplikasi: DOI bila ada, kalau tidak judul yang dinormalkan.
func (a Article) Key() string {
	if d := NormalizeDOI(a.DOI); d != "" {
		return "doi:" + d
	}
	return "title:" + TitleKey(a.Title)
}

// Rank menyatakan peringkat jurnal tempat artikel terbit.
type Rank struct {
	// Sinta bernilai 1-6, atau 0 bila tidak terakreditasi SINTA / belum diketahui.
	Sinta int `json:"sinta"`
	// Scopus bernilai true bila jurnal ada di daftar sumber Scopus yang aktif.
	Scopus bool `json:"scopus"`
	// Quartile adalah kuartil terbaik jurnal Scopus (1-4) dari SCImago
	// Journal Rank, atau 0 bila belum diketahui.
	Quartile int `json:"quartile"`
}

// Label menghasilkan teks singkat, misalnya "SINTA 2, Scopus".
func (r Rank) Label() string {
	var parts []string
	if r.Sinta > 0 {
		parts = append(parts, fmt.Sprintf("SINTA %d", r.Sinta))
	}
	if r.Scopus {
		if r.Quartile > 0 {
			parts = append(parts, fmt.Sprintf("Scopus Q%d", r.Quartile))
		} else {
			parts = append(parts, "Scopus")
		}
	}
	if len(parts) == 0 {
		return "Belum terverifikasi"
	}
	return strings.Join(parts, ", ")
}

// Known bernilai true bila jurnal terindeks SINTA atau Scopus.
func (r Rank) Known() bool { return r.Sinta > 0 || r.Scopus }

// RankFilter adalah syarat peringkat yang diminta pemakai.
type RankFilter struct {
	// Scopus: terima jurnal Scopus.
	Scopus bool `json:"scopus"`
	// Sinta berisi tingkat SINTA yang diterima, misalnya [1 2 3].
	Sinta []int `json:"sinta"`
	// Quartiles membatasi jurnal Scopus ke kuartil tertentu, misalnya [1 2].
	// Jurnal Scopus yang kuartilnya belum diketahui tidak lolos filter ini.
	Quartiles []int `json:"quartiles"`
}

// Accepts memeriksa apakah peringkat cocok dengan filter.
// Filter kosong berarti terima jurnal apa pun yang terindeks SINTA atau Scopus.
func (f RankFilter) Accepts(r Rank) bool {
	if !f.Scopus && len(f.Sinta) == 0 && len(f.Quartiles) == 0 {
		return r.Known()
	}
	if len(f.Quartiles) > 0 {
		if r.Scopus {
			for _, q := range f.Quartiles {
				if r.Quartile == q {
					return true
				}
			}
		}
	} else if f.Scopus && r.Scopus {
		return true
	}
	for _, s := range f.Sinta {
		if r.Sinta == s {
			return true
		}
	}
	return false
}

// ParseRankFilter membaca teks seperti "scopus,sinta1,sinta2", "sinta1-3"
// atau "q1-2" (jurnal Scopus kuartil 1 sampai 2).
func ParseRankFilter(s string) (RankFilter, error) {
	var f RankFilter
	for _, raw := range strings.Split(s, ",") {
		p := strings.ToLower(strings.TrimSpace(raw))
		p = strings.ReplaceAll(p, " ", "")
		switch {
		case p == "":
			continue
		case p == "scopus":
			f.Scopus = true
		case p == "sinta":
			f.Sinta = append(f.Sinta, 1, 2, 3, 4, 5, 6)
		case strings.HasPrefix(p, "q") || strings.HasPrefix(p, "scopusq") || strings.HasPrefix(p, "scopus-q"):
			body := strings.TrimLeft(strings.TrimPrefix(strings.TrimPrefix(p, "scopus"), "-"), "q")
			a, b, err := parseRange(body, raw)
			if err != nil {
				return f, err
			}
			if a < 1 || b > 4 || a > b {
				return f, fmt.Errorf("kuartil harus Q1-Q4: %q", raw)
			}
			for i := a; i <= b; i++ {
				f.Quartiles = appendUnique(f.Quartiles, i)
			}
		case strings.HasPrefix(p, "sinta") || strings.HasPrefix(p, "s"):
			body := strings.TrimPrefix(strings.TrimPrefix(p, "sinta"), "s")
			a, b, err := parseRange(body, raw)
			if err != nil {
				return f, err
			}
			if a < 1 || b > 6 || a > b {
				return f, fmt.Errorf("tingkat SINTA harus 1-6: %q", raw)
			}
			for i := a; i <= b; i++ {
				f.Sinta = appendUnique(f.Sinta, i)
			}
		default:
			return f, fmt.Errorf("jenis tidak dikenal: %q", raw)
		}
	}
	return f, nil
}

func parseRange(body, raw string) (int, int, error) {
	lo, hi := body, body
	if i := strings.Index(body, "-"); i >= 0 {
		lo, hi = body[:i], body[i+1:]
	}
	var a, b int
	if _, err := fmt.Sscanf(lo, "%d", &a); err != nil {
		return 0, 0, fmt.Errorf("jenis tidak dikenal: %q", raw)
	}
	if _, err := fmt.Sscanf(hi, "%d", &b); err != nil {
		return 0, 0, fmt.Errorf("jenis tidak dikenal: %q", raw)
	}
	return a, b, nil
}

func appendUnique(list []int, v int) []int {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

// String mengembalikan bentuk teks filter (kebalikan ParseRankFilter).
func (f RankFilter) String() string {
	var parts []string
	if f.Scopus {
		parts = append(parts, "scopus")
	}
	for _, s := range f.Sinta {
		parts = append(parts, fmt.Sprintf("sinta%d", s))
	}
	for _, q := range f.Quartiles {
		parts = append(parts, fmt.Sprintf("q%d", q))
	}
	return strings.Join(parts, ",")
}

// Query adalah permintaan pencarian dari pemakai.
type Query struct {
	Topic    string     `json:"topic"`
	Target   int        `json:"target"`
	Ranks    RankFilter `json:"ranks"`
	YearFrom int        `json:"year_from"`
	YearTo   int        `json:"year_to"`
	// OnlyOA: hanya terima artikel open access.
	OnlyOA bool `json:"only_oa"`
}

// Validate memeriksa isian Query.
func (q Query) Validate() error {
	if strings.TrimSpace(q.Topic) == "" {
		return fmt.Errorf("topik wajib diisi")
	}
	if q.Target < 1 || q.Target > 500 {
		return fmt.Errorf("jumlah artikel harus 1-500")
	}
	if q.YearFrom > 0 && q.YearTo > 0 && q.YearFrom > q.YearTo {
		return fmt.Errorf("tahun awal lebih besar dari tahun akhir")
	}
	return nil
}
