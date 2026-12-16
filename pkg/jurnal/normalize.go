package jurnal

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	doiPattern  = regexp.MustCompile(`(?i)\b(10\.\d{4,9}/[^\s"'<>]+)`)
	issnPattern = regexp.MustCompile(`(?i)\b(\d{4})-?(\d{3}[\dx])\b`)
)

// NormalizeDOI mengubah berbagai bentuk DOI (https://doi.org/..., doi:...)
// menjadi bentuk kecil tanpa awalan. Mengembalikan "" bila bukan DOI.
func NormalizeDOI(s string) string {
	m := doiPattern.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return ""
	}
	d := strings.ToLower(m[1])
	d = strings.TrimRight(d, ".,;)]}")
	return d
}

// FindDOI mencari DOI pertama di sebuah teks (URL, cuplikan, dsb).
func FindDOI(s string) string { return NormalizeDOI(s) }

// NormalizeISSN mengubah ISSN ke bentuk "1234-567X". Mengembalikan "" bila tidak valid.
func NormalizeISSN(s string) string {
	m := issnPattern.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return ""
	}
	issn := strings.ToUpper(m[1] + "-" + m[2])
	if !validISSN(issn) {
		return ""
	}
	return issn
}

// validISSN memeriksa digit cek ISSN (modulo 11).
func validISSN(issn string) bool {
	digits := strings.ReplaceAll(issn, "-", "")
	if len(digits) != 8 {
		return false
	}
	sum := 0
	for i := 0; i < 7; i++ {
		c := digits[i]
		if c < '0' || c > '9' {
			return false
		}
		sum += int(c-'0') * (8 - i)
	}
	check := (11 - sum%11) % 11
	last := digits[7]
	if check == 10 {
		return last == 'X'
	}
	return int(last-'0') == check
}

// NormalizeISSNs menormalkan dan membuang duplikat daftar ISSN.
func NormalizeISSNs(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range list {
		if n := NormalizeISSN(s); n != "" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// TitleKey menormalkan judul untuk deduplikasi: huruf kecil, tanpa aksen,
// tanpa tanda baca, spasi dirapikan.
func TitleKey(title string) string {
	t := norm.NFKD.String(strings.ToLower(title))
	var b strings.Builder
	space := false
	for _, r := range t {
		switch {
		case unicode.Is(unicode.Mn, r):
			continue
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			space = false
		default:
			if !space && b.Len() > 0 {
				b.WriteByte(' ')
				space = true
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// Seen mencatat artikel yang sudah didapat supaya tidak ada duplikat.
type Seen struct{ keys map[string]bool }

// NewSeen membuat penanda kosong.
func NewSeen() *Seen { return &Seen{keys: map[string]bool{}} }

// Add mengembalikan false bila artikel (DOI atau judulnya) sudah pernah dicatat.
func (s *Seen) Add(a Article) bool {
	keys := []string{}
	if d := NormalizeDOI(a.DOI); d != "" {
		keys = append(keys, "doi:"+d)
	}
	if t := TitleKey(a.Title); t != "" {
		keys = append(keys, "title:"+t)
	}
	if len(keys) == 0 {
		return false
	}
	for _, k := range keys {
		if s.keys[k] {
			return false
		}
	}
	for _, k := range keys {
		s.keys[k] = true
	}
	return true
}

// Len jumlah kunci yang tercatat.
func (s *Seen) Len() int { return len(s.keys) }
