package jurnal

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Store menyimpan artikel yang diterima. Implementasi Goravel ada di
// app/services; untuk uji dan CLI tersedia MemoryStore.
type Store interface {
	// Known bernilai true bila artikel sudah ada di pustaka dari pencarian sebelumnya.
	Known(ctx context.Context, a Article) bool
	// Save menyimpan artikel yang diterima untuk pencarian ini.
	Save(ctx context.Context, a Article) error
}

// EventKind jenis catatan kemajuan.
type EventKind string

const (
	EventInfo  EventKind = "info"
	EventFound EventKind = "found"
	EventWarn  EventKind = "warn"
	EventDone  EventKind = "done"
)

// Event adalah catatan kemajuan yang bisa ditampilkan ke pemakai.
type Event struct {
	Kind    EventKind `json:"kind"`
	Message string    `json:"message"`
	Found   int       `json:"found"`
	Target  int       `json:"target"`
	Article *Article  `json:"article,omitempty"`
}

// Engine adalah mesin pencari otonom. Ia menjalankan rencana langkah
// (API terbuka, cari per jurnal, lalu dorking lewat mesin pencari web)
// sampai jumlah artikel yang diminta tercapai atau semua langkah habis.
type Engine struct {
	// Unpaywall, bila diisi, dipakai untuk mengenali artikel open access
	// yang tidak ditandai oleh sumbernya (filter "hanya open access").
	Unpaywall *Unpaywall
	Crossref  *Crossref
	OpenAlex  *OpenAlex
	Web       []WebSearcher
	Client    *Client
	Verifier  *Verifier
	Store     Store
	// SkipKnown: lewati artikel yang sudah ada di pustaka dari pencarian lain.
	SkipKnown bool
	// MaxRequests membatasi total permintaan per pencarian (bawaan 200).
	MaxRequests int
	// MaxPages: halaman maksimum per kueri API (bawaan 5).
	MaxPages int
}

type runState struct {
	q        Query
	seen     *Seen
	found    int
	requests int
	emit     func(Event)
}

var errBudget = errors.New("batas permintaan tercapai")

// Run menjalankan pencarian dan mengembalikan jumlah artikel yang diterima.
func (e *Engine) Run(ctx context.Context, q Query, emit func(Event)) (int, error) {
	if err := q.Validate(); err != nil {
		return 0, err
	}
	if emit == nil {
		emit = func(Event) {}
	}
	st := &runState{q: q, seen: NewSeen(), emit: emit}
	maxPages := e.MaxPages
	if maxPages <= 0 {
		maxPages = 5
	}

	type step struct {
		label string
		run   func() error
	}
	var steps []step

	// 1. API terbuka dengan kata kunci topik.
	if e.Crossref != nil {
		steps = append(steps, step{"Crossref", func() error {
			return e.pages(ctx, st, e.Crossref, Request{Query: q.Topic}, maxPages)
		}})
	}
	if e.OpenAlex != nil && e.OpenAlex.APIKey != "" {
		steps = append(steps, step{"OpenAlex", func() error {
			return e.pages(ctx, st, e.OpenAlex, Request{Query: q.Topic, OnlyOA: q.OnlyOA}, maxPages)
		}})
	}
	// 2. Cari per jurnal: jurnal terindeks yang namanya cocok dengan topik.
	if e.Crossref != nil && e.Verifier != nil && e.Verifier.Index != nil {
		steps = append(steps, step{"jurnal yang cocok dengan topik", func() error {
			journals, err := e.Verifier.Index.Journals(ctx, q.Ranks, q.Topic, 40)
			if err != nil || len(journals) == 0 {
				return err
			}
			st.emit(Event{Kind: EventInfo, Message: fmt.Sprintf("Mencari di %d jurnal yang namanya cocok dengan topik", len(journals))})
			for _, j := range journals {
				if err := e.pages(ctx, st, e.Crossref, Request{Query: q.Topic, ISSN: j.ISSN}, 1); err != nil {
					return err
				}
				if st.done() {
					return nil
				}
			}
			return nil
		}})
	}
	// 3. Dorking lewat mesin pencari web, lalu baca meta halaman artikel.
	for _, w := range e.Web {
		w := w
		steps = append(steps, step{"web (" + w.Name() + ")", func() error {
			return e.web(ctx, st, w)
		}})
	}
	// 4. Perluas: kata kunci tanpa tanda kutip, halaman lebih dalam.
	if e.Crossref != nil {
		steps = append(steps, step{"Crossref (diperluas)", func() error {
			return e.pagesFrom(ctx, st, e.Crossref, Request{Query: q.Topic}, maxPages, maxPages*3)
		}})
	}

	for _, s := range steps {
		if st.done() {
			break
		}
		st.emit(Event{Kind: EventInfo, Message: "Mencari lewat " + s.label, Found: st.found, Target: q.Target})
		if err := s.run(); err != nil {
			if errors.Is(err, errBudget) {
				st.emit(Event{Kind: EventWarn, Message: "Batas permintaan per pencarian tercapai", Found: st.found, Target: q.Target})
				break
			}
			if ctx.Err() != nil {
				return st.found, ctx.Err()
			}
			st.emit(Event{Kind: EventWarn, Message: s.label + ": " + err.Error(), Found: st.found, Target: q.Target})
		}
	}
	msg := fmt.Sprintf("Selesai: %d dari %d artikel ditemukan", st.found, q.Target)
	if st.found < q.Target {
		msg += ". Coba topik yang lebih umum, rentang tahun lebih lebar, atau tambah sumber (OpenAlex, Brave, SearXNG) dan daftar jurnal."
	}
	st.emit(Event{Kind: EventDone, Message: msg, Found: st.found, Target: q.Target})
	return st.found, nil
}

func (st *runState) done() bool { return st.found >= st.q.Target }

func (e *Engine) budget(st *runState) error {
	max := e.MaxRequests
	if max <= 0 {
		max = 200
	}
	if st.requests >= max {
		return errBudget
	}
	st.requests++
	return nil
}

func (e *Engine) pages(ctx context.Context, st *runState, src Source, base Request, n int) error {
	return e.pagesFrom(ctx, st, src, base, 0, n)
}

func (e *Engine) pagesFrom(ctx context.Context, st *runState, src Source, base Request, from, to int) error {
	for p := from; p < to && !st.done(); p++ {
		if err := e.budget(st); err != nil {
			return err
		}
		req := base
		req.Page = p
		req.Rows = 50
		req.YearFrom, req.YearTo = st.q.YearFrom, st.q.YearTo
		items, err := src.Search(ctx, req)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}
		for i := range items {
			if st.done() {
				return nil
			}
			e.consider(ctx, st, items[i])
		}
	}
	return nil
}

func (e *Engine) web(ctx context.Context, st *runState, w WebSearcher) error {
	type call struct {
		query string
		page  int
	}
	var calls []call
	if p, ok := w.(interface{ PlainQueries() bool }); ok && p.PlainQueries() {
		// Portal jurnal (misalnya Garuda): topik apa adanya, beberapa halaman.
		for page := 1; page <= 3; page++ {
			calls = append(calls, call{st.q.Topic, page})
		}
	} else {
		for _, q := range DorkQueries(st.q.Topic, st.q.Ranks) {
			calls = append(calls, call{q, 0})
		}
	}
	for _, c := range calls {
		if st.done() {
			return nil
		}
		if err := e.budget(st); err != nil {
			return err
		}
		hits, err := w.SearchWeb(ctx, c.query, c.page)
		if err != nil {
			return err
		}
		if len(hits) == 0 && c.page > 0 {
			return nil
		}
		for _, h := range hits {
			if st.done() {
				return nil
			}
			a, err := e.resolveHit(ctx, st, h)
			if err != nil || a == nil {
				continue
			}
			e.consider(ctx, st, *a)
		}
	}
	return nil
}

// resolveHit mengubah satu hasil web menjadi artikel: lewat DOI bila
// terlihat, kalau tidak dengan membaca tag meta halaman (robots.txt dihormati).
func (e *Engine) resolveHit(ctx context.Context, st *runState, h WebHit) (*Article, error) {
	if doi := FindDOI(h.URL + " " + h.Snippet); doi != "" && e.Crossref != nil {
		if err := e.budget(st); err != nil {
			return nil, err
		}
		a, err := e.Crossref.LookupDOI(ctx, doi)
		if err == nil && a.Title != "" {
			a.Source = "web+crossref"
			return a, nil
		}
	}
	if strings.HasSuffix(strings.ToLower(h.URL), ".pdf") || e.Client == nil {
		return nil, nil
	}
	if err := e.budget(st); err != nil {
		return nil, err
	}
	page, err := e.Client.GetPage(ctx, h.URL)
	if err != nil {
		return nil, err
	}
	a := ParseCitationMeta(page, h.URL)
	if a == nil {
		return nil, nil
	}
	// Lengkapi ISSN dari Crossref bila halaman tidak mencantumkannya.
	if len(a.ISSN) == 0 && a.DOI != "" && e.Crossref != nil {
		if err := e.budget(st); err == nil {
			if full, err := e.Crossref.LookupDOI(ctx, a.DOI); err == nil {
				a.ISSN = full.ISSN
				if a.Journal == "" {
					a.Journal = full.Journal
				}
			}
		}
	}
	return a, nil
}

// consider memeriksa satu kandidat: duplikat, tahun, open access, peringkat.
func (e *Engine) consider(ctx context.Context, st *runState, a Article) {
	if strings.TrimSpace(a.Title) == "" || !st.seen.Add(a) {
		return
	}
	q := st.q
	if q.YearFrom > 0 && a.Year > 0 && a.Year < q.YearFrom {
		return
	}
	if q.YearTo > 0 && a.Year > q.YearTo {
		return
	}
	if len(a.ISSN) == 0 {
		return
	}
	if e.Verifier != nil {
		e.Verifier.Verify(ctx, &a)
	}
	if !q.Ranks.Accepts(a.Rank) {
		return
	}
	if q.OnlyOA && !a.IsOA && e.Unpaywall != nil && a.DOI != "" {
		// Sumber tidak menyebut open access; tanya Unpaywall dulu.
		if err := e.budget(st); err == nil {
			if isOA, locs, err := e.Unpaywall.Lookup(ctx, a.DOI); err == nil && isOA {
				a.IsOA = true
				for _, l := range locs {
					if l.PDFURL != "" {
						a.PDFURL = l.PDFURL
						break
					}
				}
			}
		}
	}
	if q.OnlyOA && !a.IsOA {
		return
	}
	if e.Store != nil {
		if e.SkipKnown && e.Store.Known(ctx, a) {
			return
		}
		if err := e.Store.Save(ctx, a); err != nil {
			st.emit(Event{Kind: EventWarn, Message: "Gagal menyimpan: " + err.Error()})
			return
		}
	}
	st.found++
	st.emit(Event{Kind: EventFound, Message: a.Title, Found: st.found, Target: q.Target, Article: &a})
}

// MemoryStore adalah Store di memori.
type MemoryStore struct {
	Articles []Article
	known    *Seen
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{known: NewSeen()} }

func (m *MemoryStore) Known(_ context.Context, a Article) bool {
	return !(&Seen{keys: copyKeys(m.known.keys)}).Add(a)
}

func (m *MemoryStore) Save(_ context.Context, a Article) error {
	m.known.Add(a)
	m.Articles = append(m.Articles, a)
	return nil
}

func copyKeys(in map[string]bool) map[string]bool {
	out := make(map[string]bool, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
