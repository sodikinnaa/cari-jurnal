package services

import (
	"context"
	"errors"
	"strings"
	"time"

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
	// Pakai ulang PDF yang sudah pernah diunduh untuk artikel yang sama.
	var old models.Article
	if doi := jurnal.NormalizeDOI(a.DOI); doi != "" {
		_ = facades.Orm().Query().Where("doi = ? AND pdf_path <> ''", doi).First(&old)
	}
	pdfPath := old.PdfPath
	if pdfPath != "" {
		a.IsOA = true
	} else if s.PDF != nil {
		path, err := s.PDF.Download(ctx, &a)
		switch {
		case err == nil:
			pdfPath = path
		case errors.Is(err, jurnal.ErrNotOA):
			// Artikel berbayar: cukup tautannya yang dicatat.
		case s.OnWarn != nil:
			s.OnWarn("PDF tidak diunduh (" + shorten(a.Title, 60) + "): " + err.Error())
		}
	}
	m := models.FromJurnal(s.SearchID, a)
	m.PdfPath = pdfPath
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
	row.Name, row.Sinta, row.Scopus, row.Quartile, row.Origin = merged.Name, merged.Sinta, merged.Scopus, merged.Quartile, merged.Origin
	return facades.Orm().Query().Save(&row)
}

func (JournalStore) Journals(_ context.Context, f jurnal.RankFilter, topic string, limit int) ([]jurnal.JournalInfo, error) {
	words := jurnal.TopicWords(topic)
	if len(words) == 0 {
		return nil, nil
	}
	var rankConds []string
	var args []any
	if len(f.Quartiles) > 0 {
		ph := strings.TrimSuffix(strings.Repeat("?,", len(f.Quartiles)), ",")
		rankConds = append(rankConds, "(scopus = ? AND quartile IN ("+ph+"))")
		args = append(args, true)
		for _, q := range f.Quartiles {
			args = append(args, q)
		}
	} else if f.Scopus {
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
	return jurnal.JournalInfo{ISSN: r.Issn, Name: r.Name, Sinta: r.Sinta, Scopus: r.Scopus, Quartile: r.Quartile, Origin: r.Origin}
}

// ImportJournals menyimpan daftar jurnal hasil impor. Mengembalikan jumlah
// ISSN yang disimpan. Memakai upsert berkelompok supaya daftar besar (SJR,
// Scopus: puluhan ribu ISSN) selesai dalam hitungan detik.
func ImportJournals(list []jurnal.JournalInfo) (int, error) {
	merged := map[string]jurnal.JournalInfo{}
	var order []string
	for _, info := range list {
		issn := jurnal.NormalizeISSN(info.ISSN)
		if issn == "" {
			continue
		}
		info.ISSN = issn
		if _, ok := merged[issn]; !ok {
			order = append(order, issn)
		}
		merged[issn] = jurnal.MergeJournal(merged[issn], info)
	}
	const batch = 200
	now := time.Now()
	err := facades.Orm().Transaction(func(tx orm.Query) error {
		for i := 0; i < len(order); i += batch {
			chunk := order[i:min(i+batch, len(order))]
			var sb strings.Builder
			sb.WriteString("INSERT INTO journals (issn, name, sinta, scopus, quartile, origin, created_at, updated_at) VALUES ")
			args := make([]any, 0, len(chunk)*8)
			for k, issn := range chunk {
				if k > 0 {
					sb.WriteString(",")
				}
				sb.WriteString("(?,?,?,?,?,?,?,?)")
				j := merged[issn]
				args = append(args, j.ISSN, j.Name, j.Sinta, j.Scopus, j.Quartile, j.Origin, now, now)
			}
			sb.WriteString(` ON CONFLICT(issn) DO UPDATE SET
				name = CASE WHEN journals.name = '' THEN excluded.name ELSE journals.name END,
				sinta = CASE WHEN excluded.sinta > 0 THEN excluded.sinta ELSE journals.sinta END,
				scopus = (journals.scopus OR excluded.scopus),
				quartile = CASE WHEN excluded.quartile > 0 THEN excluded.quartile ELSE journals.quartile END,
				origin = CASE WHEN journals.origin = '' THEN excluded.origin
					WHEN instr(journals.origin, excluded.origin) > 0 THEN journals.origin
					ELSE journals.origin || ',' || excluded.origin END,
				updated_at = excluded.updated_at`)
			if _, err := tx.Exec(sb.String(), args...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(order), nil
}
