package jurnal

import "context"

// Request adalah satu permintaan ke sumber data.
type Request struct {
	// Query adalah kata kunci (boleh berisi operator, untuk mesin pencari web).
	Query string
	// ISSN, bila diisi, membatasi pencarian ke satu jurnal.
	ISSN     string
	Page     int
	Rows     int
	YearFrom int
	YearTo   int
	OnlyOA   bool
}

// Source adalah sumber kandidat artikel: API terbuka atau mesin pencari web.
type Source interface {
	Name() string
	Search(ctx context.Context, req Request) ([]Article, error)
}
