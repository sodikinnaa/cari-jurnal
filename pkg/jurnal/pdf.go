package jurnal

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// ErrNotOA dikembalikan bila artikel tidak dinyatakan open access.
var ErrNotOA = errors.New("artikel tidak open access, PDF tidak diunduh")

// PDFDownloader mengunduh PDF artikel open access ke satu folder.
// Artikel berbayar tidak diunduh; cukup tautannya yang dicatat.
type PDFDownloader struct {
	Client *Client
	Dir    string
	// MaxBytes batas ukuran satu PDF (bawaan 50 MB).
	MaxBytes int64
	// Unpaywall, bila diisi, dipakai untuk mencari salinan open access lain.
	Unpaywall *Unpaywall
}

// FileName membuat nama berkas yang rapi: Penulis-Tahun-Judul.pdf
func FileName(a Article) string {
	author := "anonim"
	if len(a.Authors) > 0 {
		f := strings.Fields(a.Authors[0])
		if len(f) > 0 {
			author = f[len(f)-1]
		}
	}
	title := strings.Fields(TitleKey(a.Title))
	if len(title) > 8 {
		title = title[:8]
	}
	name := fmt.Sprintf("%s-%d-%s", TitleKey(author), a.Year, strings.Join(title, "-"))
	name = strings.ReplaceAll(name, " ", "-")
	if len(name) > 120 {
		name = name[:120]
	}
	return name + ".pdf"
}

// Download mencari dan mengunduh PDF open access, lalu mengembalikan path
// berkasnya. Urutan percobaan:
//  1. tautan PDF dari sumber (misalnya Crossref) bila artikel open access;
//  2. lokasi open access dari Unpaywall (bila email diisi), yang juga bisa
//     menandai artikel sebagai open access;
//  3. tag citation_pdf_url di halaman artikel.
//
// Artikel yang tidak open access tidak diunduh. Status open access dan
// tautan PDF yang berhasil disimpan kembali ke a.
func (d *PDFDownloader) Download(ctx context.Context, a *Article) (string, error) {
	var pdfs, pages []string
	add := func(list *[]string, u string) {
		u = strings.TrimSpace(u)
		if u == "" {
			return
		}
		for _, x := range *list {
			if x == u {
				return
			}
		}
		*list = append(*list, u)
	}
	if a.IsOA && a.PDFURL != "" {
		add(&pdfs, a.PDFURL)
		// OJS: halaman "view" galeri PDF punya padanan "download" berisi berkasnya.
		if strings.Contains(a.PDFURL, "/article/view/") {
			add(&pdfs, strings.Replace(a.PDFURL, "/article/view/", "/article/download/", 1))
		}
	}
	if d.Unpaywall != nil && a.DOI != "" {
		if isOA, locs, err := d.Unpaywall.Lookup(ctx, a.DOI); err == nil && isOA {
			a.IsOA = true
			for _, l := range locs {
				add(&pdfs, l.PDFURL)
				add(&pages, l.PageURL)
			}
		}
	}
	if !a.IsOA {
		return "", ErrNotOA
	}
	add(&pages, a.URL)
	if a.DOI != "" {
		add(&pages, "https://doi.org/"+a.DOI)
	}
	if err := os.MkdirAll(d.Dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(d.Dir, FileName(*a))
	if st, err := os.Stat(path); err == nil && st.Size() > 0 {
		return path, nil
	}

	var lastErr error = fmt.Errorf("tidak ada tautan PDF")
	tried := 0
	try := func(u string) bool {
		if tried >= 8 {
			return false
		}
		tried++
		err := d.fetch(ctx, u, path)
		if err != nil && hostNotFound(err) {
			// Banyak jurnal pindah dari www.domain ke domain (atau sebaliknya)
			// tanpa memperbarui tautan di Crossref.
			if alt := toggleWWW(u); alt != "" && tried < 8 {
				tried++
				if err2 := d.fetch(ctx, alt, path); err2 == nil {
					u, err = alt, nil
				}
			}
		}
		if err != nil {
			lastErr = err
			return false
		}
		a.PDFURL = u
		return true
	}
	for _, u := range pdfs {
		if try(u) {
			return path, nil
		}
	}
	// Cadangan: baca tautan PDF dari tag meta halaman artikel.
	for _, page := range pages {
		if tried >= 8 || strings.HasSuffix(strings.ToLower(page), ".pdf") {
			continue
		}
		body, err := d.Client.GetPage(ctx, page)
		if err != nil && hostNotFound(err) {
			if alt := toggleWWW(page); alt != "" {
				if b2, err2 := d.Client.GetPage(ctx, alt); err2 == nil {
					body, err, page = b2, nil, alt
				}
			}
		}
		if err != nil {
			lastErr = err
			continue
		}
		if m := ParseCitationMeta(body, page); m != nil && m.PDFURL != "" {
			if try(m.PDFURL) {
				return path, nil
			}
			if strings.Contains(m.PDFURL, "/article/view/") && try(strings.Replace(m.PDFURL, "/article/view/", "/article/download/", 1)) {
				return path, nil
			}
		}
	}
	return "", lastErr
}

// hostNotFound: nama host tidak terdaftar di DNS.
func hostNotFound(err error) bool {
	var dns *net.DNSError
	if errors.As(err, &dns) && dns.IsNotFound {
		return true
	}
	return strings.Contains(err.Error(), "no such host")
}

// toggleWWW menambah atau membuang awalan "www." pada host u.
func toggleWWW(u string) string {
	p, err := url.Parse(u)
	if err != nil || p.Host == "" {
		return ""
	}
	if strings.HasPrefix(p.Host, "www.") {
		p.Host = strings.TrimPrefix(p.Host, "www.")
	} else {
		p.Host = "www." + p.Host
	}
	return p.String()
}

func (d *PDFDownloader) fetch(ctx context.Context, rawURL, path string) error {
	ok, err := d.Client.Allowed(ctx, rawURL)
	if err != nil {
		return err
	}
	if !ok {
		return ErrDisallowed
	}
	resp, err := d.Client.Stream(ctx, rawURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	max := d.MaxBytes
	if max <= 0 {
		max = 50 << 20
	}
	br := bufio.NewReader(io.LimitReader(resp.Body, max+1))
	head, _ := br.Peek(5)
	if !bytes.HasPrefix(head, []byte("%PDF")) {
		return fmt.Errorf("tautan bukan berkas PDF (mungkin halaman baca online, login, atau paywall)")
	}
	tmp := path + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, br)
	f.Close()
	if err != nil {
		os.Remove(tmp)
		return err
	}
	if n > max {
		os.Remove(tmp)
		return fmt.Errorf("PDF lebih besar dari batas %d MB", max>>20)
	}
	return os.Rename(tmp, path)
}
