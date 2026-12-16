package jurnal

import (
	"bytes"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

var tagPattern = regexp.MustCompile(`<[^>]+>`)

func stripTags(s string) string {
	s = tagPattern.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}

// ParseCitationMeta membaca tag meta Highwire/Google Scholar (citation_*)
// yang dipasang hampir semua jurnal OJS, ScienceDirect, Springer, dll.
// Mengembalikan nil bila halaman bukan halaman artikel.
func ParseCitationMeta(page []byte, pageURL string) *Article {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return nil
	}
	meta := map[string][]string{}
	license := ""
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "link" {
			var rel, href string
			for _, a := range n.Attr {
				switch strings.ToLower(a.Key) {
				case "rel":
					rel = strings.ToLower(a.Val)
				case "href":
					href = a.Val
				}
			}
			if rel == "license" {
				license = href
			}
		}
		if n.Type == html.ElementNode && n.Data == "meta" {
			var name, content string
			for _, a := range n.Attr {
				switch strings.ToLower(a.Key) {
				case "name", "property":
					name = strings.ToLower(a.Val)
				case "content":
					content = strings.TrimSpace(a.Val)
				}
			}
			if name != "" && content != "" {
				meta[name] = append(meta[name], content)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	first := func(keys ...string) string {
		for _, k := range keys {
			if v := meta[k]; len(v) > 0 {
				return v[0]
			}
		}
		return ""
	}
	title := first("citation_title", "dc.title")
	if title == "" {
		return nil
	}
	a := &Article{
		Title:     title,
		Journal:   first("citation_journal_title", "dc.source"),
		Publisher: first("citation_publisher", "dc.publisher"),
		Volume:    first("citation_volume"),
		Issue:     first("citation_issue"),
		DOI:       NormalizeDOI(first("citation_doi", "dc.identifier")),
		Abstract:  first("citation_abstract", "dc.description"),
		URL:       pageURL,
		Source:    "web",
	}
	// Artikel dianggap open access hanya bila halaman menyatakan lisensi
	// Creative Commons. Selain itu PDF tidak akan diunduh.
	for _, v := range append(meta["dc.rights"], license) {
		if strings.Contains(strings.ToLower(v), "creativecommons.org") {
			a.IsOA = true
		}
	}
	a.Authors = append(a.Authors, meta["citation_author"]...)
	if len(a.Authors) == 0 {
		a.Authors = append(a.Authors, meta["dc.creator"]...)
	}
	a.ISSN = NormalizeISSNs(meta["citation_issn"])
	if fp := first("citation_firstpage"); fp != "" {
		a.Pages = fp
		if lp := first("citation_lastpage"); lp != "" {
			a.Pages += "-" + lp
		}
	}
	if d := first("citation_publication_date", "citation_date", "dc.date"); len(d) >= 4 {
		if y, err := strconv.Atoi(d[:4]); err == nil {
			a.Year = y
		}
	}
	if pdf := first("citation_pdf_url"); pdf != "" {
		if u, err := url.Parse(pageURL); err == nil {
			if p, err := u.Parse(pdf); err == nil {
				a.PDFURL = p.String()
			}
		}
	}
	return a
}
