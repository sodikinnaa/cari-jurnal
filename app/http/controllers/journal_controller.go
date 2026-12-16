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
	kind, err := jurnal.ParseListKind(ctx.Request().Input("kind"))
	if err != nil {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{"error": err.Error()})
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

// Settings menampilkan pengaturan dan sumber yang aktif. Kunci API tidak
// pernah dikirim ke browser, hanya keterangan sudah diisi atau belum.
func (r *JournalController) Settings(ctx http.Context) http.Response {
	return ctx.Response().Success().Json(settingsPayload())
}

func settingsPayload() http.Json {
	return http.Json{
		"data_dir":        services.DataDir(),
		"pdf_dir":         services.PDFDir(),
		"definitions":     services.Settings,
		"values":          services.SettingsView(),
		"crossref":        true,
		"crossref_polite": services.SettingString("crossref_mailto") != "",
		"unpaywall":       services.UnpaywallEmail() != "",
		"openalex":        services.SettingString("openalex_api_key") != "",
		"brave":           services.SettingString("brave_api_key") != "",
		"searxng":         services.SettingString("searxng_url") != "",
		"garuda":          services.SettingBool("garuda", true),
		"sinta_online":    services.SettingBool("sinta_online", true),
		"download_pdf":    services.SettingBool("download_pdf", true),
	}
}

// UpdateSettings menyimpan perubahan dari halaman Pengaturan.
func (r *JournalController) UpdateSettings(ctx http.Context) http.Response {
	var body map[string]any
	if err := ctx.Request().Bind(&body); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "format pengaturan tidak terbaca"})
	}
	if err := services.UpdateSettings(body); err != nil {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{"error": err.Error()})
	}
	return ctx.Response().Success().Json(settingsPayload())
}

// CheckSources mencoba setiap sumber dari jaringan komputer ini.
func (r *JournalController) CheckSources(ctx http.Context) http.Response {
	return ctx.Response().Success().Json(http.Json{"sources": services.CheckSources(ctx.Context())})
}
