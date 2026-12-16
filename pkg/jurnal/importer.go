package jurnal

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ListKind adalah jenis daftar jurnal yang diimpor.
type ListKind string

const (
	// ListScopus: "Scopus Source List" dari Elsevier (xlsx atau csv).
	ListScopus ListKind = "scopus"
	// ListSinta: daftar jurnal SINTA (kolom nama, ISSN, dan peringkat S1-S6).
	ListSinta ListKind = "sinta"
	// ListSJR: daftar SCImago Journal Rank (scimagojr.com, berkas .csv
	// berpemisah titik koma). Berisi jurnal Scopus beserta kuartilnya.
	ListSJR ListKind = "sjr"
)

// ParseListKind membaca jenis daftar dari teks.
func ParseListKind(s string) (ListKind, error) {
	switch k := ListKind(strings.ToLower(strings.TrimSpace(s))); k {
	case ListScopus, ListSinta, ListSJR:
		return k, nil
	}
	return "", fmt.Errorf("jenis daftar harus scopus, sinta, atau sjr")
}

// ImportFile membaca daftar jurnal dari berkas .csv atau .xlsx.
func ImportFile(path string, kind ListKind) ([]JournalInfo, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".xlsx", ".xlsm":
		f, err := excelize.OpenFile(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		sheets := f.GetSheetList()
		if len(sheets) == 0 {
			return nil, fmt.Errorf("berkas tidak punya sheet")
		}
		rows, err := f.GetRows(sheets[0])
		if err != nil {
			return nil, err
		}
		return ImportRows(rows, kind)
	case ".csv", ".txt", ".tsv":
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return ImportCSV(f, kind)
	default:
		return nil, fmt.Errorf("format berkas belum didukung: %s (pakai .csv atau .xlsx)", filepath.Ext(path))
	}
}

// ImportCSV membaca daftar jurnal dari CSV (pemisah koma atau titik koma).
func ImportCSV(r io.Reader, kind ListKind) ([]JournalInfo, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	firstLine, _, _ := strings.Cut(text, "\n")
	cr := csv.NewReader(strings.NewReader(text))
	switch {
	case strings.Count(firstLine, "\t") > strings.Count(firstLine, ","):
		cr.Comma = '\t'
	case strings.Count(firstLine, ";") > strings.Count(firstLine, ","):
		cr.Comma = ';'
	}
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	return ImportRows(rows, kind)
}

// ImportRows memetakan baris tabel (baris pertama = judul kolom) ke JournalInfo.
// Kolom dikenali dari namanya, jadi urutan kolom bebas.
func ImportRows(rows [][]string, kind ListKind) ([]JournalInfo, error) {
	if len(rows) < 2 {
		return nil, fmt.Errorf("berkas kosong")
	}
	nameCol, rankCol, activeCol, typeCol, quartCol := -1, -1, -1, -1, -1
	var issnCols []int
	for i, h := range rows[0] {
		h = strings.ToLower(strings.TrimSpace(h))
		switch {
		case strings.Contains(h, "issn"):
			issnCols = append(issnCols, i)
		case quartCol < 0 && strings.Contains(h, "quartile"):
			quartCol = i
		case nameCol < 0 && (h == "source title" || h == "title" || h == "name" || h == "nama" ||
			h == "nama jurnal" || h == "journal" || h == "journal name" || h == "judul"):
			nameCol = i
		case rankCol < 0 && (strings.Contains(h, "sinta") || strings.Contains(h, "akreditasi") ||
			strings.Contains(h, "peringkat") || h == "rank" || h == "level"):
			rankCol = i
		case activeCol < 0 && strings.Contains(h, "active"):
			activeCol = i
		case typeCol < 0 && (h == "source type" || h == "type"):
			typeCol = i
		}
	}
	if len(issnCols) == 0 {
		return nil, fmt.Errorf("kolom ISSN tidak ditemukan di baris judul")
	}
	if kind == ListSinta && rankCol < 0 {
		return nil, fmt.Errorf("kolom peringkat SINTA tidak ditemukan (beri judul kolom 'sinta' atau 'akreditasi')")
	}
	cell := func(row []string, i int) string {
		if i < 0 || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}
	var out []JournalInfo
	for _, row := range rows[1:] {
		if kind == ListScopus || kind == ListSJR {
			if a := strings.ToLower(cell(row, activeCol)); a != "" && strings.HasPrefix(a, "inactive") {
				continue
			}
			if t := strings.ToLower(cell(row, typeCol)); t != "" && !strings.Contains(t, "journal") {
				continue
			}
		}
		info := JournalInfo{Name: cell(row, nameCol), Origin: string(kind) + "-list"}
		switch kind {
		case ListScopus:
			info.Scopus = true
			info.Quartile = parseQuartile(cell(row, quartCol))
		case ListSJR:
			// SJR dihitung dari data Scopus, jadi semua isinya jurnal Scopus.
			info.Scopus = true
			info.Quartile = parseQuartile(cell(row, quartCol))
		case ListSinta:
			info.Sinta = parseSintaLevel(cell(row, rankCol))
			if info.Sinta == 0 {
				continue
			}
		}
		for _, c := range issnCols {
			// SJR menulis beberapa ISSN dalam satu sel: "15424863, 00079235".
			for _, issn := range strings.FieldsFunc(cell(row, c), func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
				// Daftar Scopus menulis ISSN tanpa tanda hubung, kadang kehilangan nol di depan.
				if len(issn) > 0 && len(issn) < 8 && !strings.Contains(issn, "-") {
					issn = strings.Repeat("0", 8-len(issn)) + issn
				}
				if n := NormalizeISSN(issn); n != "" {
					j := info
					j.ISSN = n
					out = append(out, j)
				}
			}
		}
	}
	return out, nil
}

func parseQuartile(s string) int {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) == 2 && s[0] == 'Q' && s[1] >= '1' && s[1] <= '4' {
		return int(s[1] - '0')
	}
	return 0
}

func parseSintaLevel(s string) int {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, "SINTA")
	s = strings.TrimPrefix(strings.TrimSpace(s), "S")
	if len(s) > 0 {
		if n, err := strconv.Atoi(s[:1]); err == nil && n >= 1 && n <= 6 {
			return n
		}
	}
	return 0
}
