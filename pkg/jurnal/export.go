package jurnal

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

// WriteBibTeX menulis artikel dalam format BibTeX (@article).
func WriteBibTeX(w io.Writer, articles []Article) error {
	used := map[string]int{}
	for _, a := range articles {
		key := citeKey(a)
		used[key]++
		if used[key] > 1 {
			key += string(rune('a' + used[key] - 2))
		}
		fields := [][2]string{
			{"title", a.Title},
			{"author", strings.Join(a.Authors, " and ")},
			{"journal", a.Journal},
			{"year", yearStr(a.Year)},
			{"volume", a.Volume},
			{"number", a.Issue},
			{"pages", strings.ReplaceAll(a.Pages, "-", "--")},
			{"publisher", a.Publisher},
			{"issn", strings.Join(a.ISSN, ", ")},
			{"doi", a.DOI},
			{"url", a.URL},
			{"note", a.Rank.Label()},
		}
		if _, err := fmt.Fprintf(w, "@article{%s,\n", key); err != nil {
			return err
		}
		for _, f := range fields {
			if strings.TrimSpace(f[1]) == "" {
				continue
			}
			if _, err := fmt.Fprintf(w, "  %s = {%s},\n", f[0], bibEscape(f[1])); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprint(w, "}\n\n"); err != nil {
			return err
		}
	}
	return nil
}

// WriteRIS menulis artikel dalam format RIS (dibaca Mendeley, Zotero, EndNote).
func WriteRIS(w io.Writer, articles []Article) error {
	for _, a := range articles {
		lines := []string{"TY  - JOUR"}
		add := func(tag, v string) {
			if v = strings.TrimSpace(v); v != "" {
				lines = append(lines, tag+"  - "+strings.ReplaceAll(v, "\n", " "))
			}
		}
		add("TI", a.Title)
		for _, au := range a.Authors {
			add("AU", au)
		}
		add("PY", yearStr(a.Year))
		add("JO", a.Journal)
		add("VL", a.Volume)
		add("IS", a.Issue)
		if sp, ep, ok := strings.Cut(a.Pages, "-"); ok {
			add("SP", sp)
			add("EP", ep)
		} else {
			add("SP", a.Pages)
		}
		add("PB", a.Publisher)
		for _, i := range a.ISSN {
			add("SN", i)
		}
		add("DO", a.DOI)
		add("UR", a.URL)
		add("L1", a.PDFURL)
		add("AB", a.Abstract)
		add("N1", a.Rank.Label())
		lines = append(lines, "ER  - ", "")
		if _, err := io.WriteString(w, strings.Join(lines, "\n")+"\n"); err != nil {
			return err
		}
	}
	return nil
}

func yearStr(y int) string {
	if y <= 0 {
		return ""
	}
	return fmt.Sprint(y)
}

func citeKey(a Article) string {
	author := "anon"
	if len(a.Authors) > 0 {
		f := strings.Fields(a.Authors[0])
		if len(f) > 0 {
			author = f[len(f)-1]
		}
	}
	word := ""
	for _, w := range strings.Fields(TitleKey(a.Title)) {
		if len(w) > 3 {
			word = w
			break
		}
	}
	key := TitleKey(author) + yearStr(a.Year) + word
	var b strings.Builder
	for _, r := range key {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "artikel"
	}
	return b.String()
}

func bibEscape(s string) string {
	r := strings.NewReplacer("{", "\\{", "}", "\\}", "&", "\\&", "%", "\\%", "$", "\\$", "#", "\\#", "_", "\\_")
	return r.Replace(s)
}
