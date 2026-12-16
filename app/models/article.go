package models

import (
	"encoding/json"

	"github.com/goravel/framework/database/orm"

	"github.com/sodikinnaa/cari-jurnal/pkg/jurnal"
)

// Article adalah artikel yang ditemukan untuk satu pencarian.
type Article struct {
	orm.Model
	SearchID  uint   `json:"search_id"`
	Doi       string `json:"doi"`
	TitleKey  string `json:"-"`
	Title     string `json:"title"`
	Authors   string `json:"authors"` // JSON array
	Year      int    `json:"year"`
	Journal   string `json:"journal"`
	Issn      string `json:"issn"` // dipisah koma
	Publisher string `json:"publisher"`
	Volume    string `json:"volume"`
	Issue     string `json:"issue"`
	Pages     string `json:"pages"`
	Abstract  string `json:"abstract"`
	Url       string `json:"url"`
	PdfUrl    string `json:"pdf_url"`
	PdfPath   string `json:"pdf_path"`
	IsOa      bool   `json:"is_oa"`
	Source    string `json:"source"`
	Sinta     int    `json:"sinta"`
	Scopus    bool   `json:"scopus"`
	Quartile  int    `json:"quartile"`
}

// FromJurnal mengubah artikel mesin menjadi model database.
func FromJurnal(searchID uint, a jurnal.Article) Article {
	authors, _ := json.Marshal(a.Authors)
	issn := ""
	for i, s := range a.ISSN {
		if i > 0 {
			issn += ","
		}
		issn += s
	}
	return Article{
		SearchID: searchID, Doi: jurnal.NormalizeDOI(a.DOI), TitleKey: jurnal.TitleKey(a.Title),
		Title: a.Title, Authors: string(authors), Year: a.Year, Journal: a.Journal, Issn: issn,
		Publisher: a.Publisher, Volume: a.Volume, Issue: a.Issue, Pages: a.Pages, Abstract: a.Abstract,
		Url: a.URL, PdfUrl: a.PDFURL, IsOa: a.IsOA, Source: a.Source, Sinta: a.Rank.Sinta, Scopus: a.Rank.Scopus, Quartile: a.Rank.Quartile,
	}
}

// ToJurnal mengubah model database kembali menjadi artikel mesin (untuk ekspor).
func (m Article) ToJurnal() jurnal.Article {
	var authors []string
	_ = json.Unmarshal([]byte(m.Authors), &authors)
	var issn []string
	if m.Issn != "" {
		for _, s := range splitComma(m.Issn) {
			issn = append(issn, s)
		}
	}
	return jurnal.Article{
		DOI: m.Doi, Title: m.Title, Authors: authors, Year: m.Year, Journal: m.Journal, ISSN: issn,
		Publisher: m.Publisher, Volume: m.Volume, Issue: m.Issue, Pages: m.Pages, Abstract: m.Abstract,
		URL: m.Url, PDFURL: m.PdfUrl, IsOA: m.IsOa, Source: m.Source,
		Rank: jurnal.Rank{Sinta: m.Sinta, Scopus: m.Scopus, Quartile: m.Quartile},
	}
}

func splitComma(s string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			if i > start {
				out = append(out, s[start:i])
			}
			start = i + 1
		}
	}
	return out
}
