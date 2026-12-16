package jurnal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// Crossref memakai REST API Crossref (gratis, tanpa kunci).
// Dengan Mailto terisi, permintaan masuk "polite pool" yang lebih longgar.
// Dokumentasi: https://www.crossref.org/documentation/retrieve-metadata/rest-api/
type Crossref struct {
	Client  *Client
	Mailto  string
	BaseURL string
}

func (c *Crossref) Name() string { return "crossref" }

func (c *Crossref) base() string {
	if c.BaseURL != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return "https://api.crossref.org"
}

func (c *Crossref) Search(ctx context.Context, req Request) ([]Article, error) {
	rows := req.Rows
	if rows <= 0 || rows > 100 {
		rows = 50
	}
	v := url.Values{}
	if req.Query != "" {
		v.Set("query.bibliographic", req.Query)
	}
	v.Set("rows", strconv.Itoa(rows))
	v.Set("offset", strconv.Itoa(req.Page*rows))
	filters := []string{"type:journal-article"}
	if req.ISSN != "" {
		filters = append(filters, "issn:"+req.ISSN)
	}
	if req.YearFrom > 0 {
		filters = append(filters, fmt.Sprintf("from-pub-date:%d", req.YearFrom))
	}
	if req.YearTo > 0 {
		filters = append(filters, fmt.Sprintf("until-pub-date:%d", req.YearTo))
	}
	v.Set("filter", strings.Join(filters, ","))
	v.Set("select", "DOI,title,author,container-title,ISSN,issued,publisher,URL,link,volume,issue,page,abstract,license")
	if c.Mailto != "" {
		v.Set("mailto", c.Mailto)
	}
	body, err := c.Client.Get(ctx, c.base()+"/works?"+v.Encode(), nil)
	if err != nil {
		return nil, err
	}
	return parseCrossref(body)
}

// LookupDOI mengambil metadata satu DOI dari Crossref.
func (c *Crossref) LookupDOI(ctx context.Context, doi string) (*Article, error) {
	q := ""
	if c.Mailto != "" {
		q = "?mailto=" + url.QueryEscape(c.Mailto)
	}
	body, err := c.Client.Get(ctx, c.base()+"/works/"+url.PathEscape(doi)+q, nil)
	if err != nil {
		return nil, err
	}
	var one struct {
		Message crossrefItem `json:"message"`
	}
	if err := json.Unmarshal(body, &one); err != nil {
		return nil, err
	}
	a := one.Message.article()
	return &a, nil
}

type crossrefItem struct {
	DOI    string   `json:"DOI"`
	Title  []string `json:"title"`
	Author []struct {
		Given  string `json:"given"`
		Family string `json:"family"`
		Name   string `json:"name"`
	} `json:"author"`
	Container []string `json:"container-title"`
	ISSN      []string `json:"ISSN"`
	Issued    struct {
		DateParts [][]int `json:"date-parts"`
	} `json:"issued"`
	Publisher string `json:"publisher"`
	URL       string `json:"URL"`
	Link      []struct {
		URL         string `json:"URL"`
		ContentType string `json:"content-type"`
	} `json:"link"`
	Volume   string `json:"volume"`
	Issue    string `json:"issue"`
	Page     string `json:"page"`
	Abstract string `json:"abstract"`
	License  []struct {
		URL string `json:"URL"`
	} `json:"license"`
}

func parseCrossref(body []byte) ([]Article, error) {
	var resp struct {
		Message struct {
			Items []crossrefItem `json:"items"`
		} `json:"message"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("crossref: %w", err)
	}
	out := make([]Article, 0, len(resp.Message.Items))
	for _, it := range resp.Message.Items {
		out = append(out, it.article())
	}
	return out, nil
}

func (it crossrefItem) article() Article {
	a := Article{
		DOI:       NormalizeDOI(it.DOI),
		Publisher: it.Publisher,
		URL:       it.URL,
		Volume:    it.Volume,
		Issue:     it.Issue,
		Pages:     it.Page,
		Abstract:  stripTags(it.Abstract),
		ISSN:      NormalizeISSNs(it.ISSN),
		Source:    "crossref",
	}
	if len(it.Title) > 0 {
		a.Title = strings.TrimSpace(it.Title[0])
	}
	if len(it.Container) > 0 {
		a.Journal = it.Container[0]
	}
	if len(it.Issued.DateParts) > 0 && len(it.Issued.DateParts[0]) > 0 {
		a.Year = it.Issued.DateParts[0][0]
	}
	for _, au := range it.Author {
		name := strings.TrimSpace(au.Given + " " + au.Family)
		if name == "" {
			name = au.Name
		}
		if name != "" {
			a.Authors = append(a.Authors, name)
		}
	}
	// Crossref tidak menjamin status open access. PDF hanya dicatat bila
	// lisensinya Creative Commons (terbuka) dan tautannya bertipe PDF.
	open := false
	for _, l := range it.License {
		if strings.Contains(l.URL, "creativecommons.org") {
			open = true
		}
	}
	a.IsOA = open
	if open {
		for _, l := range it.Link {
			if strings.Contains(l.ContentType, "pdf") {
				a.PDFURL = l.URL
				break
			}
		}
	}
	return a
}
