package jurnal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// OpenAlex memakai API OpenAlex. Sejak 2026 API ini memerlukan kunci API
// gratis (https://openalex.org/settings/api). Tanpa kunci, sumber ini dilewati.
type OpenAlex struct {
	Client  *Client
	APIKey  string
	BaseURL string
}

func (o *OpenAlex) Name() string { return "openalex" }

func (o *OpenAlex) base() string {
	if o.BaseURL != "" {
		return strings.TrimRight(o.BaseURL, "/")
	}
	return "https://api.openalex.org"
}

func (o *OpenAlex) Search(ctx context.Context, req Request) ([]Article, error) {
	if o.APIKey == "" {
		return nil, nil
	}
	rows := req.Rows
	if rows <= 0 || rows > 100 {
		rows = 50
	}
	v := url.Values{}
	if req.Query != "" {
		v.Set("search", req.Query)
	}
	v.Set("per_page", strconv.Itoa(rows))
	v.Set("page", strconv.Itoa(req.Page+1))
	filters := []string{"type:article"}
	if req.ISSN != "" {
		filters = append(filters, "primary_location.source.issn:"+req.ISSN)
	}
	switch {
	case req.YearFrom > 0 && req.YearTo > 0:
		filters = append(filters, fmt.Sprintf("publication_year:%d-%d", req.YearFrom, req.YearTo))
	case req.YearFrom > 0:
		filters = append(filters, fmt.Sprintf("publication_year:>%d", req.YearFrom-1))
	case req.YearTo > 0:
		filters = append(filters, fmt.Sprintf("publication_year:<%d", req.YearTo+1))
	}
	if req.OnlyOA {
		filters = append(filters, "is_oa:true")
	}
	v.Set("filter", strings.Join(filters, ","))
	v.Set("api_key", o.APIKey)
	body, err := o.Client.Get(ctx, o.base()+"/works?"+v.Encode(), nil)
	if err != nil {
		return nil, err
	}
	return parseOpenAlex(body)
}

func parseOpenAlex(body []byte) ([]Article, error) {
	var resp struct {
		Results []struct {
			DOI         string `json:"doi"`
			Title       string `json:"title"`
			DisplayName string `json:"display_name"`
			Year        int    `json:"publication_year"`
			Authorships []struct {
				Author struct {
					DisplayName string `json:"display_name"`
				} `json:"author"`
			} `json:"authorships"`
			PrimaryLocation *struct {
				LandingPageURL string `json:"landing_page_url"`
				Source         *struct {
					DisplayName          string   `json:"display_name"`
					ISSN                 []string `json:"issn"`
					ISSNL                string   `json:"issn_l"`
					HostOrganizationName string   `json:"host_organization_name"`
				} `json:"source"`
			} `json:"primary_location"`
			BestOALocation *struct {
				PDFURL string `json:"pdf_url"`
			} `json:"best_oa_location"`
			OpenAccess struct {
				IsOA  bool   `json:"is_oa"`
				OAURL string `json:"oa_url"`
			} `json:"open_access"`
			Biblio struct {
				Volume    string `json:"volume"`
				Issue     string `json:"issue"`
				FirstPage string `json:"first_page"`
				LastPage  string `json:"last_page"`
			} `json:"biblio"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("openalex: %w", err)
	}
	out := make([]Article, 0, len(resp.Results))
	for _, r := range resp.Results {
		a := Article{
			DOI:    NormalizeDOI(r.DOI),
			Title:  r.Title,
			Year:   r.Year,
			Volume: r.Biblio.Volume,
			Issue:  r.Biblio.Issue,
			IsOA:   r.OpenAccess.IsOA,
			Source: "openalex",
		}
		if a.Title == "" {
			a.Title = r.DisplayName
		}
		if r.Biblio.FirstPage != "" {
			a.Pages = r.Biblio.FirstPage
			if r.Biblio.LastPage != "" {
				a.Pages += "-" + r.Biblio.LastPage
			}
		}
		for _, au := range r.Authorships {
			if au.Author.DisplayName != "" {
				a.Authors = append(a.Authors, au.Author.DisplayName)
			}
		}
		if pl := r.PrimaryLocation; pl != nil {
			a.URL = pl.LandingPageURL
			if s := pl.Source; s != nil {
				a.Journal = s.DisplayName
				a.Publisher = s.HostOrganizationName
				a.ISSN = NormalizeISSNs(append([]string{s.ISSNL}, s.ISSN...))
			}
		}
		if a.IsOA && r.BestOALocation != nil {
			a.PDFURL = r.BestOALocation.PDFURL
		}
		if a.URL == "" && a.DOI != "" {
			a.URL = "https://doi.org/" + a.DOI
		}
		out = append(out, a)
	}
	return out, nil
}
