package jurnal

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
)

// Unpaywall mencari salinan open access yang legal untuk satu DOI
// (https://unpaywall.org/products/api). Gratis; wajib menyertakan email.
type Unpaywall struct {
	Client  *Client
	Email   string
	BaseURL string
}

// OALocation adalah satu tempat artikel bisa dibaca gratis.
type OALocation struct {
	PDFURL  string
	PageURL string
	License string
}

// Lookup mengembalikan status open access dan lokasi-lokasinya, yang
// terbaik lebih dulu. Mengembalikan false bila email belum diisi.
func (u *Unpaywall) Lookup(ctx context.Context, doi string) (bool, []OALocation, error) {
	doi = NormalizeDOI(doi)
	if u == nil || u.Email == "" || doi == "" {
		return false, nil, nil
	}
	base := u.BaseURL
	if base == "" {
		base = "https://api.unpaywall.org"
	}
	body, err := u.Client.Get(ctx, strings.TrimRight(base, "/")+"/v2/"+url.PathEscape(doi)+"?email="+url.QueryEscape(u.Email), nil)
	if err != nil {
		return false, nil, err
	}
	return parseUnpaywall(body)
}

func parseUnpaywall(body []byte) (bool, []OALocation, error) {
	type loc struct {
		URLForPDF string `json:"url_for_pdf"`
		URL       string `json:"url"`
		License   string `json:"license"`
	}
	var resp struct {
		IsOA         bool  `json:"is_oa"`
		BestLocation *loc  `json:"best_oa_location"`
		Locations    []loc `json:"oa_locations"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return false, nil, err
	}
	var out []OALocation
	seen := map[string]bool{}
	add := func(l *loc) {
		if l == nil {
			return
		}
		key := l.URLForPDF + "|" + l.URL
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, OALocation{PDFURL: l.URLForPDF, PageURL: l.URL, License: l.License})
	}
	add(resp.BestLocation)
	for i := range resp.Locations {
		add(&resp.Locations[i])
	}
	return resp.IsOA, out, nil
}
