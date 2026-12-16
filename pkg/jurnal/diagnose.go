package jurnal

import (
	"context"
	"errors"
	"strconv"
	"time"
)

// SourceCheck adalah hasil pengecekan satu sumber data.
type SourceCheck struct {
	Name    string `json:"name"`
	Status  string `json:"status"` // ok, gagal, dilewati
	Detail  string `json:"detail"`
	Elapsed string `json:"elapsed"`
}

// CheckSources mencoba setiap sumber dengan satu permintaan kecil, supaya
// pemakai tahu sumber mana yang bisa dijangkau dari jaringannya.
// Sumber bernilai nil dilewati.
func CheckSources(ctx context.Context, e *Engine, sinta *SintaWeb, garuda *Garuda) []SourceCheck {
	var out []SourceCheck
	run := func(name string, skip string, f func(ctx context.Context) (string, error)) {
		if skip != "" {
			out = append(out, SourceCheck{Name: name, Status: "dilewati", Detail: skip})
			return
		}
		cctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		start := time.Now()
		detail, err := f(cctx)
		c := SourceCheck{Name: name, Status: "ok", Detail: detail, Elapsed: time.Since(start).Round(time.Millisecond).String()}
		if err != nil {
			c.Status = "gagal"
			c.Detail = err.Error()
			if errors.Is(err, context.DeadlineExceeded) {
				c.Detail = "tidak menjawab (mungkin diblokir dari jaringan ini)"
			} else if Blocked(err) {
				c.Detail = err.Error() + ": situs menolak akses otomatis dari jaringan ini"
			}
		}
		out = append(out, c)
	}
	const topic = "sistem informasi"
	run("Crossref", skipIf(e.Crossref == nil, "tidak aktif"), func(ctx context.Context) (string, error) {
		list, err := e.Crossref.Search(ctx, Request{Query: topic, Rows: 3})
		return countDetail(len(list), "artikel"), err
	})
	run("OpenAlex", skipIf(e.OpenAlex == nil || e.OpenAlex.APIKey == "", "kunci API belum diisi"), func(ctx context.Context) (string, error) {
		list, err := e.OpenAlex.Search(ctx, Request{Query: topic, Rows: 3})
		return countDetail(len(list), "artikel"), err
	})
	run("Unpaywall", skipIf(e.Unpaywall == nil || e.Unpaywall.Email == "", "email belum diisi"), func(ctx context.Context) (string, error) {
		isOA, locs, err := e.Unpaywall.Lookup(ctx, "10.29207/resti.v3i1.777")
		if err != nil {
			return "", err
		}
		if !isOA {
			return "terjangkau, contoh DOI tidak tercatat open access", nil
		}
		return countDetail(len(locs), "lokasi open access untuk contoh DOI"), nil
	})
	run("SINTA", skipIf(sinta == nil, "pengecekan online dimatikan"), func(ctx context.Context) (string, error) {
		level, name, err := sinta.Lookup(ctx, "2580-0760")
		if err != nil {
			return "", err
		}
		if level == 0 {
			return "terjangkau, tapi tingkat untuk contoh ISSN tidak terbaca (pola halaman mungkin berubah)", errors.New("tingkat SINTA tidak terbaca")
		}
		return "contoh ISSN 2580-0760: SINTA " + itoa(level) + " " + name, nil
	})
	for _, w := range append([]WebSearcher{garudaOrNil(garuda)}, e.Web...) {
		if w == nil {
			continue
		}
		if _, isGaruda := w.(*Garuda); isGaruda && garuda == nil {
			continue
		}
		w := w
		q := topic
		if p, ok := w.(interface{ PlainQueries() bool }); !ok || !p.PlainQueries() {
			q = DorkQueries(topic, RankFilter{})[0]
		}
		run(labelOf(w.Name()), "", func(ctx context.Context) (string, error) {
			hits, err := w.SearchWeb(ctx, q, 1)
			return countDetail(len(hits), "hasil"), err
		})
	}
	return out
}

func garudaOrNil(g *Garuda) WebSearcher {
	if g == nil {
		return nil
	}
	return g
}

func labelOf(name string) string {
	switch name {
	case "garuda":
		return "Garuda"
	case "brave":
		return "Brave Search"
	case "searxng":
		return "SearXNG"
	}
	return name
}

func skipIf(cond bool, why string) string {
	if cond {
		return why
	}
	return ""
}

func countDetail(n int, what string) string { return itoa(n) + " " + what }

func itoa(n int) string { return strconv.Itoa(n) }
