package services

import (
	"context"
	"strings"

	"github.com/goravel/framework/contracts/database/orm"

	"github.com/sodikinnaa/cari-jurnal/app/facades"
	"github.com/sodikinnaa/cari-jurnal/app/models"
	"github.com/sodikinnaa/cari-jurnal/pkg/jurnal"
)

// ArticleStore menyimpan artikel satu pencarian ke SQLite dan,
// bila diaktifkan, langsung mengunduh PDF open access-nya.
type ArticleStore struct {
	SearchID uint
	PDF      *jurnal.PDFDownloader
	OnWarn   func(string)
}

func (s *ArticleStore) Known(_ context.Context, a jurnal.Article) bool {
	q := facades.Orm().Query().Model(&models.Article{})
	if doi := jurnal.NormalizeDOI(a.DOI); doi != "" {
		q = q.Where("doi = ?", doi).OrWhere("title_key = ?", jurnal.TitleKey(a.Title))
	} else {
		q = q.Where("title_key = ?", jurnal.TitleKey(a.Title))
	}
	exists, err := q.Exists()
	return err == nil && exists
}

func (s *ArticleStore) Save(ctx context.Context, a jurnal.Article) error {
	m := models.FromJurnal(s.SearchID, a)
	// Pakai ulang PDF yang sudah pernah diunduh untuk artikel yang sama.
	var old models.Article
	if m.Doi != "" {
		_ = facades.Orm().Query().Where("doi = ? AND pdf_path <> ''", m.Doi).First(&old)
	}
	if old.PdfPath != "" {
		m.PdfPath = old.PdfPath
	} else if s.PDF != nil && a.IsOA && a.PDFURL != "" {
		if path, err := s.PDF.Download(ctx, a); err == nil {
			m.PdfPath = path
		} else if s.OnWarn != nil {
			s.OnWarn("PDF tidak diunduh (" + shorten(a.Title, 60) + "): " + err.Error())
		}
	}
	return facades.Orm().Query().Create(&m)
}

func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "..."
}

// JournalStore adalah indeks peringkat jurnal di tabel journals.
type JournalStore struct{}

func (JournalStore) Lookup(_ context.Context, issns []string) (jurnal.JournalInfo, bool) {
	list := jurnal.NormalizeISSNs(issns)
	if len(list) == 0 {
		return jurnal.JournalInfo{}, false
	}
	vals := make([]any, len(list))
	for i, v := range list {
		vals[i] = v
	}
	var rows []models.Journal
	if err := facades.Orm().Query().WhereIn("issn", vals).Get(&rows); err != nil || len(rows) == 0 {
		return jurnal.JournalInfo{}, false
	}
	var merged jurnal.JournalInfo
	for _, r := range rows {
		merged = jurnal.MergeJournal(merged, toInfo(r))
	}
	return merged, true
}

func (JournalStore) Remember(_ context.Context, info jurnal.JournalInfo) error {
	issn := jurnal.NormalizeISSN(info.ISSN)
	if issn == "" {
		return nil
	}
	info.ISSN = issn
	var row models.Journal
	if err := facades.Orm().Query().Where("issn = ?", issn).FirstOrNew(&row, models.Journal{Issn: issn}); err != nil {
		return err
	}
	merged := jurnal.MergeJournal(toInfo(row), info)
	row.Name, row.Sinta, row.Scopus, row.Origin = merged.Name, merged.Sinta, merged.Scopus, merged.Origin
	return facades.Orm().Query().Save(&row)
}

func (JournalStore) Journals(_ context.Context, f jurnal.RankFilter, topic string, limit int) ([]jurnal.JournalInfo, error) {
	words := jurnal.TopicWords(topic)
	if len(words) == 0 {
		return nil, nil
	}
	var rankConds []string
	var args []any
	if f.Scopus {
		rankConds = append(rankConds, "scopus = ?")
		args = append(args, true)
	}
	if len(f.Sinta) > 0 {
		ph := strings.TrimSuffix(strings.Repeat("?,", len(f.Sinta)), ",")
		rankConds = append(rankConds, "sinta IN ("+ph+")")
		for _, s := range f.Sinta {
			args = append(args, s)
		}
	}
	if len(rankConds) == 0 {
		rankConds = append(rankConds, "(sinta > 0 OR scopus = ?)")
		args = append(args, true)
	}
	var nameConds []string
	for _, w := range words {
		nameConds = append(nameConds, "LOWER(name) LIKE ?")
		args = append(args, "%"+w+"%")
	}
	where := "(" + strings.Join(rankConds, " OR ") + ") AND (" + strings.Join(nameConds, " OR ") + ")"
	var rows []models.Journal
	if err := facades.Orm().Query().Where(where, args...).Limit(limit).Get(&rows); err != nil {
		return nil, err
	}
	out := make([]jurnal.JournalInfo, 0, len(rows))
	for _, r := range rows {
		out = append(out, toInfo(r))
	}
	return out, nil
}

func toInfo(r models.Journal) jurnal.JournalInfo {
	return jurnal.JournalInfo{ISSN: r.Issn, Name: r.Name, Sinta: r.Sinta, Scopus: r.Scopus, Origin: r.Origin}
}

// ImportJournals menyimpan daftar jurnal hasil impor. Mengembalikan jumlah baris.
func ImportJournals(list []jurnal.JournalInfo) (int, error) {
	n := 0
	err := facades.Orm().Transaction(func(tx orm.Query) error {
		for _, info := range list {
			var row models.Journal
			if err := tx.Where("issn = ?", info.ISSN).FirstOrNew(&row, models.Journal{Issn: info.ISSN}); err != nil {
				return err
			}
			merged := jurnal.MergeJournal(toInfo(row), info)
			row.Name, row.Sinta, row.Scopus, row.Origin = merged.Name, merged.Sinta, merged.Scopus, merged.Origin
			if err := tx.Save(&row); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}
