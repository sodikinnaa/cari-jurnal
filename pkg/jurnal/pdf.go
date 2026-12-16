package jurnal

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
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

// Download mengunduh PDF dan mengembalikan path berkasnya.
func (d *PDFDownloader) Download(ctx context.Context, a Article) (string, error) {
	if !a.IsOA || a.PDFURL == "" {
		return "", ErrNotOA
	}
	if err := os.MkdirAll(d.Dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(d.Dir, FileName(a))
	if st, err := os.Stat(path); err == nil && st.Size() > 0 {
		return path, nil
	}
	ok, err := d.Client.Allowed(ctx, a.PDFURL)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrDisallowed
	}
	resp, err := d.Client.Stream(ctx, a.PDFURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	max := d.MaxBytes
	if max <= 0 {
		max = 50 << 20
	}
	br := bufio.NewReader(io.LimitReader(resp.Body, max+1))
	head, _ := br.Peek(5)
	if !bytes.HasPrefix(head, []byte("%PDF")) {
		return "", fmt.Errorf("tautan bukan berkas PDF (mungkin halaman login atau paywall)")
	}
	tmp := path + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	n, err := io.Copy(f, br)
	f.Close()
	if err != nil {
		os.Remove(tmp)
		return "", err
	}
	if n > max {
		os.Remove(tmp)
		return "", fmt.Errorf("PDF lebih besar dari batas %d MB", max>>20)
	}
	return path, os.Rename(tmp, path)
}
