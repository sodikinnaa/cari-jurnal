package controllers

import (
	"io"
	"os"
	"path/filepath"

	"github.com/goravel/framework/contracts/http"

	"github.com/sodikinnaa/cari-jurnal/app/facades"
	"github.com/sodikinnaa/cari-jurnal/app/models"
	"github.com/sodikinnaa/cari-jurnal/app/services"
	"github.com/sodikinnaa/cari-jurnal/pkg/jurnal"
)

type JournalController struct{}

func NewJournalController() *JournalController { return &JournalController{} }

// Stats menampilkan jumlah jurnal di daftar lokal.
func (r *JournalController) Stats(ctx http.Context) http.Response {
	var total, scopus, sinta int64
	total, _ = facades.Orm().Query().Model(&models.Journal{}).Count()
	scopus, _ = facades.Orm().Query().Model(&models.Journal{}).Where("scopus = ?", true).Count()
	sinta, _ = facades.Orm().Query().Model(&models.Journal{}).Where("sinta > ?", 0).Count()
	return ctx.Response().Success().Json(http.Json{"total": total, "scopus": scopus, "sinta": sinta})
}

// Import menerima berkas daftar jurnal (.csv atau .xlsx) jenis scopus/sinta.
func (r *JournalController) Import(ctx http.Context) http.Response {
	kind := jurnal.ListKind(ctx.Request().Input("kind"))
	if kind != jurnal.ListScopus && kind != jurnal.ListSinta {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{"error": "jenis daftar harus scopus atau sinta"})
	}
	file, err := ctx.Request().File("file")
	if err != nil {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{"error": "berkas wajib diunggah"})
	}
	ext := filepath.Ext(file.GetClientOriginalName())
	tmp, err := os.CreateTemp("", "daftar-jurnal-*"+ext)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": err.Error()})
	}
	defer os.Remove(tmp.Name())
	src, err := os.Open(file.File())
	if err == nil {
		_, err = io.Copy(tmp, src)
		src.Close()
	}
	tmp.Close()
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": err.Error()})
	}
	list, err := jurnal.ImportFile(tmp.Name(), kind)
	if err != nil {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{"error": err.Error()})
	}
	n, err := services.ImportJournals(list)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": err.Error()})
	}
	return ctx.Response().Success().Json(http.Json{"imported": n})
}

// Settings menampilkan sumber yang aktif (tanpa membocorkan kunci API).
func (r *JournalController) Settings(ctx http.Context) http.Response {
	cfg := facades.Config()
	return ctx.Response().Success().Json(http.Json{
		"data_dir":        services.DataDir(),
		"pdf_dir":         services.PDFDir(),
		"crossref":        true,
		"crossref_polite": cfg.GetString("carijurnal.crossref_mailto") != "",
		"openalex":        cfg.GetString("carijurnal.openalex_api_key") != "",
		"brave":           cfg.GetString("carijurnal.brave_api_key") != "",
		"searxng":         cfg.GetString("carijurnal.searxng_url") != "",
		"sinta_online":    cfg.GetBool("carijurnal.sinta_online", true),
		"download_pdf":    cfg.GetBool("carijurnal.download_pdf", true),
	})
}
