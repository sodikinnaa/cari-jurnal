//go:build live

// Uji ke layanan sungguhan. Tidak ikut `go test ./...` biasa; jalankan dengan
//
//	go test -tags live -run Live -v ./pkg/jurnal/
//
// OpenAlex, Brave dan SearXNG dilewati bila kunci atau alamatnya kosong.
package jurnal

import (
	"context"
	"os"
	"testing"
	"time"
)

func liveClient() *Client {
	c := NewClient("")
	if mail := os.Getenv("CROSSREF_MAILTO"); mail != "" {
		c.UserAgent += " mailto:" + mail
	}
	return c
}

func liveCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)
	return ctx
}

func TestLiveCrossref(t *testing.T) {
	ctx := liveCtx(t)
	cr := &Crossref{Client: liveClient(), Mailto: os.Getenv("CROSSREF_MAILTO")}
	list, err := cr.Search(ctx, Request{Query: "sistem informasi", Rows: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) == 0 {
		t.Fatal("Crossref tidak mengembalikan artikel")
	}
	var withDOI *Article
	for i := range list {
		t.Logf("%d | %s | %s | %v", list[i].Year, list[i].Title, list[i].Journal, list[i].ISSN)
		if withDOI == nil && list[i].DOI != "" {
			withDOI = &list[i]
		}
	}
	if withDOI == nil {
		t.Fatal("tidak ada artikel ber-DOI")
	}
	got, err := cr.LookupDOI(ctx, withDOI.DOI)
	if err != nil || got == nil || got.DOI != withDOI.DOI {
		t.Fatalf("LookupDOI(%s) = %+v, %v", withDOI.DOI, got, err)
	}

	// Pencarian dibatasi satu jurnal (dipakai langkah "per jurnal").
	byISSN, err := cr.Search(ctx, Request{Query: "sistem", ISSN: "2580-0760", Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(byISSN) == 0 {
		t.Fatal("pencarian per ISSN tidak mengembalikan artikel")
	}
	for _, a := range byISSN {
		t.Logf("ISSN 2580-0760: %s | OA=%v | PDF=%s", a.Title, a.IsOA, a.PDFURL)
	}
}

func TestLiveOpenAlex(t *testing.T) {
	key := os.Getenv("OPENALEX_API_KEY")
	if key == "" {
		t.Skip("OPENALEX_API_KEY kosong")
	}
	list, err := (&OpenAlex{Client: liveClient(), APIKey: key}).Search(liveCtx(t), Request{Query: "sistem informasi", Rows: 10, OnlyOA: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) == 0 {
		t.Fatal("OpenAlex tidak mengembalikan artikel")
	}
	for _, a := range list {
		t.Logf("%d | %s | %s | PDF=%s", a.Year, a.Title, a.Journal, a.PDFURL)
	}
}

func TestLiveBrave(t *testing.T) {
	key := os.Getenv("BRAVE_API_KEY")
	if key == "" {
		t.Skip("BRAVE_API_KEY kosong")
	}
	testLiveWeb(t, &Brave{Client: liveClient(), APIKey: key})
}

func TestLiveSearXNG(t *testing.T) {
	u := os.Getenv("SEARXNG_URL")
	if u == "" {
		t.Skip("SEARXNG_URL kosong")
	}
	testLiveWeb(t, &SearXNG{Client: liveClient(), BaseURL: u})
}

func testLiveWeb(t *testing.T, w WebSearcher) {
	queries := DorkQueries("sistem informasi", RankFilter{})
	hits, err := w.SearchWeb(liveCtx(t), queries[0], 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) == 0 {
		t.Fatalf("%s tidak mengembalikan hasil untuk %q", w.Name(), queries[0])
	}
	for _, h := range hits {
		t.Logf("%s | %s", h.Title, h.URL)
	}
}

// TestLiveSinta memeriksa pola pembaca halaman SINTA. Situs SINTA bisa
// berubah atau menolak robot, jadi uji ini berdiri sendiri di CI.
func TestLiveSinta(t *testing.T) {
	s := &SintaWeb{Client: liveClient()}
	level, name, err := s.Lookup(liveCtx(t), "2580-0760")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("SINTA 2580-0760: tingkat %d, nama %q", level, name)
	if level == 0 {
		t.Fatal("tingkat SINTA tidak terbaca; pola halaman SINTA mungkin berubah")
	}
}

func unpaywallEmail() string {
	if e := os.Getenv("UNPAYWALL_EMAIL"); e != "" {
		return e
	}
	return os.Getenv("CROSSREF_MAILTO")
}

func TestLiveUnpaywall(t *testing.T) {
	mail := unpaywallEmail()
	if mail == "" {
		t.Skip("UNPAYWALL_EMAIL dan CROSSREF_MAILTO kosong")
	}
	ctx := liveCtx(t)
	u := &Unpaywall{Client: liveClient(), Email: mail}
	isOA, locs, err := u.Lookup(ctx, "10.29207/resti.v3i1.777")
	if err != nil {
		t.Fatal(err)
	}
	if !isOA || len(locs) == 0 {
		t.Fatalf("artikel RESTI seharusnya open access, dapat isOA=%v lokasi=%d", isOA, len(locs))
	}
	t.Logf("lokasi open access: %+v", locs[0])
}

// Tautan PDF di Crossref untuk artikel ini memakai host yang sudah tidak ada;
// pengunduh harus menemukan PDF lewat halaman artikel (citation_pdf_url).
func TestLivePDFFallback(t *testing.T) {
	ctx := liveCtx(t)
	client := liveClient()
	cr := &Crossref{Client: client, Mailto: os.Getenv("CROSSREF_MAILTO")}
	a, err := cr.LookupDOI(ctx, "10.29207/resti.v3i1.777")
	if err != nil {
		t.Fatal(err)
	}
	d := &PDFDownloader{Client: client, Dir: t.TempDir()}
	if mail := unpaywallEmail(); mail != "" {
		d.Unpaywall = &Unpaywall{Client: client, Email: mail}
	}
	path, err := d.Download(ctx, a)
	if err != nil {
		t.Fatalf("PDF tidak terunduh: %v (tautan Crossref: %s)", err, a.PDFURL)
	}
	t.Logf("PDF terunduh dari %s ke %s", a.PDFURL, path)
}

func TestLiveGaruda(t *testing.T) {
	ctx := liveCtx(t)
	g := &Garuda{Client: liveClient()}
	hits, err := g.SearchWeb(ctx, "sistem informasi", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) == 0 {
		t.Fatal("Garuda tidak mengembalikan tautan artikel (pola halaman mungkin berubah)")
	}
	for i, h := range hits {
		if i == 5 {
			break
		}
		t.Logf("%s", h.URL)
	}
}
