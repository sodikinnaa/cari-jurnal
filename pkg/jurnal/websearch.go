package jurnal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// WebHit adalah satu hasil mesin pencari web.
type WebHit struct {
	URL     string
	Title   string
	Snippet string
}

// WebSearcher adalah mesin pencari web yang menerima kueri bergaya "dork"
// (site:, inurl:, filetype:, tanda kutip). Cari Jurnal tidak menggores
// halaman hasil Google secara langsung karena melanggar ketentuan Google
// dan selalu berakhir di CAPTCHA; yang dipakai adalah API resmi.
type WebSearcher interface {
	Name() string
	SearchWeb(ctx context.Context, query string, page int) ([]WebHit, error)
}

// Brave memakai Brave Search API (ada kredit gratis bulanan).
// Dokumentasi: https://api-dashboard.search.brave.com/app/documentation
type Brave struct {
	Client  *Client
	APIKey  string
	BaseURL string
}

func (b *Brave) Name() string { return "brave" }

func (b *Brave) SearchWeb(ctx context.Context, query string, page int) ([]WebHit, error) {
	if b.APIKey == "" {
		return nil, nil
	}
	base := b.BaseURL
	if base == "" {
		base = "https://api.search.brave.com/res/v1/web/search"
	}
	v := url.Values{}
	v.Set("q", query)
	v.Set("count", "20")
	v.Set("offset", strconv.Itoa(page))
	body, err := b.Client.Get(ctx, base+"?"+v.Encode(), map[string]string{
		"X-Subscription-Token": b.APIKey,
		"Accept":               "application/json",
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Web struct {
			Results []struct {
				URL         string `json:"url"`
				Title       string `json:"title"`
				Description string `json:"description"`
			} `json:"results"`
		} `json:"web"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("brave: %w", err)
	}
	hits := make([]WebHit, 0, len(resp.Web.Results))
	for _, r := range resp.Web.Results {
		hits = append(hits, WebHit{URL: r.URL, Title: stripTags(r.Title), Snippet: stripTags(r.Description)})
	}
	return hits, nil
}

// SearXNG memakai instance SearXNG milik sendiri (format JSON harus diaktifkan
// di settings.yml instance tersebut). SearXNG meneruskan kueri ke banyak mesin.
type SearXNG struct {
	Client  *Client
	BaseURL string
}

func (s *SearXNG) Name() string { return "searxng" }

func (s *SearXNG) SearchWeb(ctx context.Context, query string, page int) ([]WebHit, error) {
	if s.BaseURL == "" {
		return nil, nil
	}
	v := url.Values{}
	v.Set("q", query)
	v.Set("format", "json")
	v.Set("pageno", strconv.Itoa(page+1))
	body, err := s.Client.Get(ctx, strings.TrimRight(s.BaseURL, "/")+"/search?"+v.Encode(), nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Results []struct {
			URL     string `json:"url"`
			Title   string `json:"title"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("searxng: %w", err)
	}
	hits := make([]WebHit, 0, len(resp.Results))
	for _, r := range resp.Results {
		hits = append(hits, WebHit{URL: r.URL, Title: r.Title, Snippet: r.Content})
	}
	return hits, nil
}

// DorkQueries menyusun kueri bergaya Google dorking untuk satu topik.
// Kueri diurutkan dari yang paling tepat ke yang paling luas; mesin
// memakai kueri berikutnya hanya bila jumlah artikel belum tercapai.
func DorkQueries(topic string, f RankFilter) []string {
	t := strings.TrimSpace(topic)
	quoted := `"` + t + `"`
	qs := []string{}
	scopus := f.Scopus || len(f.Quartiles) > 0
	if len(f.Sinta) > 0 || (!scopus && len(f.Sinta) == 0) {
		// Jurnal Indonesia umumnya memakai OJS: URL /index.php/<jurnal>/article/view/<id>.
		qs = append(qs,
			quoted+` inurl:"article/view" site:ac.id`,
			quoted+` inurl:"index.php" "Sinta" site:ac.id`,
			quoted+` "terakreditasi" "SINTA" jurnal`,
			quoted+` inurl:"article/view" site:or.id`,
			quoted+` filetype:pdf site:ac.id jurnal`,
		)
	}
	if scopus || len(f.Sinta) == 0 {
		qs = append(qs,
			quoted+` "doi.org" journal article`,
			quoted+` site:sciencedirect.com OR site:springer.com OR site:mdpi.com OR site:tandfonline.com`,
			quoted+` filetype:pdf "journal" "doi"`,
		)
	}
	qs = append(qs, t+` jurnal "doi"`)
	return qs
}
