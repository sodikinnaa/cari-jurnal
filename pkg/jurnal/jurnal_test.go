package jurnal

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"https://doi.org/10.1234/ABC.5": "10.1234/abc.5",
		"doi:10.31849/jip.v19i1.123.":   "10.31849/jip.v19i1.123",
		"bukan doi":                     "",
	}
	for in, want := range cases {
		if got := NormalizeDOI(in); got != want {
			t.Errorf("NormalizeDOI(%q) = %q, want %q", in, got, want)
		}
	}
	if got := NormalizeISSN("0378-5955"); got != "0378-5955" {
		t.Errorf("ISSN valid ditolak: %q", got)
	}
	if got := NormalizeISSN("03785955"); got != "0378-5955" {
		t.Errorf("ISSN tanpa tanda hubung: %q", got)
	}
	if got := NormalizeISSN("0378-5956"); got != "" {
		t.Errorf("ISSN dengan digit cek salah diterima: %q", got)
	}
	if TitleKey("Analisis  Sentimen: Twitter!") != TitleKey("analisis sentimen twitter") {
		t.Error("TitleKey tidak menyamakan judul")
	}
}

func TestSeenDedup(t *testing.T) {
	s := NewSeen()
	if !s.Add(Article{DOI: "10.1234/a", Title: "Judul A"}) {
		t.Fatal("artikel pertama ditolak")
	}
	if s.Add(Article{DOI: "https://doi.org/10.1234/A", Title: "Lain"}) {
		t.Error("DOI sama tidak terdeteksi")
	}
	if s.Add(Article{Title: "judul a"}) {
		t.Error("judul sama tidak terdeteksi")
	}
}

func TestRankFilter(t *testing.T) {
	f, err := ParseRankFilter("scopus, sinta1-2")
	if err != nil {
		t.Fatal(err)
	}
	if !f.Accepts(Rank{Scopus: true}) || !f.Accepts(Rank{Sinta: 2}) || f.Accepts(Rank{Sinta: 3}) {
		t.Errorf("filter salah: %+v", f)
	}
	if _, err := ParseRankFilter("sinta9"); err == nil {
		t.Error("sinta9 seharusnya ditolak")
	}
	empty := RankFilter{}
	if empty.Accepts(Rank{}) || !empty.Accepts(Rank{Sinta: 6}) {
		t.Error("filter kosong harus menerima jurnal terindeks saja")
	}
}

func TestRobots(t *testing.T) {
	r := parseRobots("User-agent: *\nDisallow: /admin\nAllow: /admin/public\n\nUser-agent: BadBot\nDisallow: /", "CariJurnal/0.1")
	if r.allowed("/admin/x") || !r.allowed("/admin/public/y") || !r.allowed("/index.php/jurnal") {
		t.Error("aturan robots.txt salah dibaca")
	}
	mine := parseRobots("User-agent: CariJurnal\nDisallow: /\n", "CariJurnal/0.1")
	if mine.allowed("/apa/saja") {
		t.Error("aturan khusus agen kita diabaikan")
	}
}

const ojsPage = `<html><head>
<meta name="citation_title" content="Analisis Sentimen Ulasan Aplikasi">
<meta name="citation_author" content="Budi Santoso">
<meta name="citation_author" content="Siti Aminah">
<meta name="citation_journal_title" content="Jurnal Informatika Contoh">
<meta name="citation_issn" content="0378-5955">
<meta name="citation_publication_date" content="2023/05/01">
<meta name="citation_volume" content="7"><meta name="citation_issue" content="2">
<meta name="citation_firstpage" content="10"><meta name="citation_lastpage" content="20">
<meta name="citation_doi" content="10.5555/jic.v7i2.1">
<meta name="citation_pdf_url" content="/index.php/jic/article/download/1/2">
<link rel="license" href="https://creativecommons.org/licenses/by-sa/4.0">
</head><body></body></html>`

func TestParseCitationMeta(t *testing.T) {
	a := ParseCitationMeta([]byte(ojsPage), "https://jurnal.contoh.ac.id/index.php/jic/article/view/1")
	if a == nil {
		t.Fatal("meta tidak terbaca")
	}
	if a.DOI != "10.5555/jic.v7i2.1" || a.Year != 2023 || len(a.Authors) != 2 || a.Pages != "10-20" || !a.IsOA {
		t.Errorf("meta salah: %+v", a)
	}
	if a.PDFURL != "https://jurnal.contoh.ac.id/index.php/jic/article/download/1/2" {
		t.Errorf("pdf url salah: %s", a.PDFURL)
	}
}

func TestImportRows(t *testing.T) {
	scopus, err := ImportCSV(strings.NewReader("Sourcerecord ID,Source Title,Print-ISSN,E-ISSN,Active or Inactive,Source Type\n1,Hearing Research,3785955,,Active,Journal\n2,Lama,00000000,,Inactive,Journal\n"), ListScopus)
	if err != nil {
		t.Fatal(err)
	}
	if len(scopus) != 1 || scopus[0].ISSN != "0378-5955" || !scopus[0].Scopus {
		t.Errorf("impor Scopus salah: %+v", scopus)
	}
	sinta, err := ImportCSV(strings.NewReader("nama;p-issn;e-issn;akreditasi\nJurnal Informatika Contoh;0378-5955;;S2\nTanpa;1234-5678;;\n"), ListSinta)
	if err != nil {
		t.Fatal(err)
	}
	if len(sinta) != 1 || sinta[0].Sinta != 2 {
		t.Errorf("impor SINTA salah: %+v", sinta)
	}
}

func TestParseSintaSearch(t *testing.T) {
	page := `<div class="affil-name mb-3"><a href="/journals/profile/1">Jurnal Contoh</a></div>
	<div class="affil-abbrev">P-ISSN : 03785955 | E-ISSN : 12345678</div>
	<span class="num-stat accredited"><i></i> S3 Accredited</span>`
	level, name := parseSintaSearch(page, "0378-5955")
	if level != 3 || name != "Jurnal Contoh" {
		t.Errorf("got %d %q", level, name)
	}
	if level, _ := parseSintaSearch(page, "2222-2222"); level != 0 {
		t.Error("ISSN lain tidak boleh cocok")
	}
}

type fakeWeb struct{ hits []WebHit }

func (f fakeWeb) Name() string { return "palsu" }
func (f fakeWeb) SearchWeb(context.Context, string, int) ([]WebHit, error) {
	return f.hits, nil
}

func crossrefServer(t *testing.T) *httptest.Server {
	t.Helper()
	item := func(doi, title, issn string, year int) string {
		return fmt.Sprintf(`{"DOI":%q,"title":[%q],"author":[{"given":"Ani","family":"Wijaya"}],"container-title":["Jurnal"],"ISSN":[%q],"issued":{"date-parts":[[%d]]},"license":[{"URL":"https://creativecommons.org/licenses/by/4.0"}],"link":[{"URL":"https://contoh/%s.pdf","content-type":"application/pdf"}]}`, doi, title, issn, year, doi)
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/works/") {
			fmt.Fprintf(w, `{"message":%s}`, item("10.9999/web", "Ditemukan Lewat Web", "0378-5955", 2022))
			return
		}
		if r.URL.Query().Get("offset") != "0" {
			fmt.Fprint(w, `{"message":{"items":[]}}`)
			return
		}
		items := []string{
			item("10.1234/a", "Artikel Scopus", "0378-5955", 2021),
			item("10.1234/a", "Artikel Scopus (duplikat)", "0378-5955", 2021),
			item("10.1234/b", "Artikel Tidak Terindeks", "2049-3630", 2021),
			item("10.1234/c", "Artikel Terlalu Lama", "0378-5955", 2001),
		}
		fmt.Fprintf(w, `{"message":{"items":[%s]}}`, strings.Join(items, ","))
	}))
}

func TestEngineRun(t *testing.T) {
	srv := crossrefServer(t)
	defer srv.Close()
	client := NewClient("CariJurnalTest/1.0")
	client.PerHost = time.Millisecond
	store := NewMemoryStore()
	cr := &Crossref{Client: client, BaseURL: srv.URL}
	e := &Engine{
		Crossref: cr,
		Client:   client,
		Web:      []WebSearcher{fakeWeb{hits: []WebHit{{URL: "https://doi.org/10.9999/web"}}}},
		Verifier: &Verifier{Index: NewMemoryIndex(JournalInfo{ISSN: "0378-5955", Name: "Hearing", Scopus: true})},
		Store:    store,
	}
	var events []Event
	found, err := e.Run(context.Background(), Query{Topic: "pendengaran", Target: 2, YearFrom: 2015, Ranks: RankFilter{Scopus: true}}, func(ev Event) {
		events = append(events, ev)
	})
	if err != nil {
		t.Fatal(err)
	}
	if found != 2 || len(store.Articles) != 2 {
		t.Fatalf("ditemukan %d, disimpan %d: %+v", found, len(store.Articles), store.Articles)
	}
	if store.Articles[0].DOI != "10.1234/a" || store.Articles[1].DOI != "10.9999/web" {
		t.Errorf("urutan/isi salah: %+v", store.Articles)
	}
	if events[len(events)-1].Kind != EventDone {
		t.Error("event terakhir harus done")
	}
}

func TestExport(t *testing.T) {
	a := Article{Title: "Uji {Kurung} & Data", Authors: []string{"Budi Santoso", "Siti Aminah"}, Year: 2024, Journal: "J", DOI: "10.1234/x", Pages: "1-9", ISSN: []string{"0378-5955"}, Rank: Rank{Sinta: 2}}
	var bib, ris bytes.Buffer
	if err := WriteBibTeX(&bib, []Article{a, a}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(bib.String(), "@article{santoso2024kurung,") || !strings.Contains(bib.String(), "@article{santoso2024kurunga,") ||
		!strings.Contains(bib.String(), `\{Kurung\} \& Data`) || !strings.Contains(bib.String(), "pages = {1--9}") {
		t.Errorf("bibtex salah:\n%s", bib.String())
	}
	if err := WriteRIS(&ris, []Article{a}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"TY  - JOUR", "AU  - Siti Aminah", "SP  - 1", "EP  - 9", "DO  - 10.1234/x", "N1  - SINTA 2", "ER  - "} {
		if !strings.Contains(ris.String(), want) {
			t.Errorf("RIS tidak memuat %q:\n%s", want, ris.String())
		}
	}
}

func TestPDFDownload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nDisallow: /tertutup\n")
		case "/ok.pdf":
			fmt.Fprint(w, "%PDF-1.7 isi")
		case "/login":
			fmt.Fprint(w, "<html>silakan login</html>")
		}
	}))
	defer srv.Close()
	c := NewClient("")
	c.PerHost = time.Millisecond
	d := &PDFDownloader{Client: c, Dir: t.TempDir()}
	base := Article{Title: "Judul PDF", Authors: []string{"Budi"}, Year: 2020, IsOA: true}

	ok := base
	ok.PDFURL = srv.URL + "/ok.pdf"
	path, err := d.Download(context.Background(), ok)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); !bytes.HasPrefix(b, []byte("%PDF")) || filepath.Base(path) != "budi-2020-judul-pdf.pdf" {
		t.Errorf("berkas salah: %s", path)
	}
	login := base
	login.Title, login.PDFURL = "Lain", srv.URL+"/login"
	if _, err := d.Download(context.Background(), login); err == nil {
		t.Error("halaman HTML seharusnya ditolak")
	}
	blocked := base
	blocked.Title, blocked.PDFURL = "Blok", srv.URL+"/tertutup/a.pdf"
	if _, err := d.Download(context.Background(), blocked); err != ErrDisallowed {
		t.Errorf("robots.txt diabaikan: %v", err)
	}
	paid := base
	paid.IsOA = false
	paid.PDFURL = srv.URL + "/ok.pdf"
	if _, err := d.Download(context.Background(), paid); err != ErrNotOA {
		t.Error("artikel berbayar tidak boleh diunduh")
	}
}
