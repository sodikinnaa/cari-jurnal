package jurnal

import (
	"context"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Garuda mencari di Garuda (Garba Rujukan Digital, Kemdiktisaintek), portal
// artikel jurnal Indonesia. Garuda tidak menyediakan API, jadi yang dibaca
// adalah halaman hasil pencarian publiknya (robots.txt dihormati, laju
// dibatasi). Dari tiap hasil, yang diambil hanya DOI dan tautan ke halaman
// artikel di jurnal aslinya; metadata lengkap lalu dibaca dari Crossref atau
// tag meta halaman artikel itu.
//
// Catatan: situs Garuda bisa menolak akses dari jaringan di luar Indonesia
// (misalnya server GitHub). Jalankan `cari-jurnal artisan cek:sumber` untuk
// melihat apakah Garuda bisa dijangkau dari komputer Anda.
type Garuda struct {
	Client  *Client
	BaseURL string
}

func (g *Garuda) Name() string { return "garuda" }

// PlainQueries: Garuda dicari dengan topik apa adanya, tanpa operator dorking.
func (g *Garuda) PlainQueries() bool { return true }

func (g *Garuda) base() string {
	if g.BaseURL != "" {
		return strings.TrimRight(g.BaseURL, "/")
	}
	return "https://garuda.kemdiktisaintek.go.id"
}

func (g *Garuda) SearchWeb(ctx context.Context, query string, page int) ([]WebHit, error) {
	u := g.base() + "/documents?select=title&q=" + url.QueryEscape(query)
	if page > 1 {
		u += "&page=" + strconv.Itoa(page)
	}
	body, err := g.Client.GetPage(ctx, u)
	if err != nil {
		return nil, err
	}
	return parseGaruda(string(body), g.base()), nil
}

var (
	garudaLinkPattern = regexp.MustCompile(`(?is)<a\b[^>]*\bhref\s*=\s*["']([^"']+)["'][^>]*>(.*?)</a>`)
	garudaDOIText     = regexp.MustCompile(`(?i)\b(10\.\d{4,9}/[^\s"'<>]+)`)
)

// parseGaruda mengambil DOI dan tautan artikel dari halaman hasil Garuda.
// Sengaja tidak bergantung pada nama kelas HTML tertentu supaya tetap
// bekerja bila tampilan Garuda berubah.
func parseGaruda(page, base string) []WebHit {
	var hits []WebHit
	seen := map[string]bool{}
	add := func(h WebHit) {
		key := h.URL
		if doi := FindDOI(h.URL); doi != "" {
			key = "doi:" + doi
		}
		if seen[key] {
			return
		}
		seen[key] = true
		hits = append(hits, h)
	}
	baseURL, _ := url.Parse(base)
	for _, m := range garudaLinkPattern.FindAllStringSubmatch(page, -1) {
		href := html.UnescapeString(strings.TrimSpace(m[1]))
		text := strings.TrimSpace(stripTags(m[2]))
		if href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(href, "javascript:") {
			continue
		}
		if baseURL != nil {
			if ref, err := baseURL.Parse(href); err == nil {
				href = ref.String()
			}
		}
		switch {
		case FindDOI(href) != "" && strings.Contains(href, "doi.org"):
			add(WebHit{URL: "https://doi.org/" + FindDOI(href), Title: text})
		case strings.Contains(href, "/article/view/") && (baseURL == nil || !strings.Contains(href, baseURL.Host)):
			// Tautan "sumber asli" ke halaman artikel di jurnal OJS.
			add(WebHit{URL: href, Title: text})
		}
	}
	// DOI yang hanya tertulis sebagai teks, tanpa tautan.
	for _, m := range garudaDOIText.FindAllStringSubmatch(stripTags(page), -1) {
		if doi := NormalizeDOI(m[1]); doi != "" {
			add(WebHit{URL: "https://doi.org/" + doi})
		}
	}
	return hits
}
