package routes

import (
	nethttp "net/http"

	"github.com/goravel/framework/contracts/http"

	"github.com/sodikinnaa/cari-jurnal/app/facades"
	"github.com/sodikinnaa/cari-jurnal/app/http/controllers"
	"github.com/sodikinnaa/cari-jurnal/app/services"
	"github.com/sodikinnaa/cari-jurnal/resources"
)

func Web() {
	route := facades.Route()

	// Tampilan web (satu halaman, disematkan di dalam executable).
	route.Get("/", func(ctx http.Context) http.Response {
		return ctx.Response().Data(http.StatusOK, "text/html; charset=utf-8", resources.IndexHTML)
	})
	// PDF open access yang sudah diunduh.
	route.StaticFS("/pdf", nethttp.Dir(services.PDFDir()))

	search := controllers.NewSearchController()
	journal := controllers.NewJournalController()
	route.Get("/api/searches", search.Index)
	route.Post("/api/searches", search.Store)
	route.Get("/api/searches/{id}", search.Show)
	route.Post("/api/searches/{id}/cancel", search.Cancel)
	route.Get("/api/searches/{id}/export/{format}", search.Export)
	route.Get("/api/journals/stats", journal.Stats)
	route.Post("/api/journals/import", journal.Import)
	route.Get("/api/settings", journal.Settings)
	route.Put("/api/settings", journal.UpdateSettings)
	route.Post("/api/sources/check", journal.CheckSources)
}
