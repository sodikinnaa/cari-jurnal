package controllers

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/goravel/framework/contracts/http"

	"github.com/sodikinnaa/cari-jurnal/app/facades"
	"github.com/sodikinnaa/cari-jurnal/app/models"
	"github.com/sodikinnaa/cari-jurnal/app/services"
	"github.com/sodikinnaa/cari-jurnal/pkg/jurnal"
)

type SearchController struct{}

func NewSearchController() *SearchController { return &SearchController{} }

// Index menampilkan riwayat pencarian terbaru.
func (r *SearchController) Index(ctx http.Context) http.Response {
	var list []models.Search
	if err := facades.Orm().Query().Select("id", "topic", "target", "ranks", "year_from", "year_to", "only_oa", "status", "found", "message", "created_at").
		OrderByDesc("id").Limit(50).Get(&list); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": err.Error()})
	}
	return ctx.Response().Success().Json(http.Json{"data": list})
}

type storeRequest struct {
	Topic    string `json:"topic" form:"topic"`
	Target   int    `json:"target" form:"target"`
	Ranks    string `json:"ranks" form:"ranks"`
	YearFrom int    `json:"year_from" form:"year_from"`
	YearTo   int    `json:"year_to" form:"year_to"`
	OnlyOA   bool   `json:"only_oa" form:"only_oa"`
}

// Store membuat pencarian baru lalu langsung menjalankannya di latar belakang.
func (r *SearchController) Store(ctx http.Context) http.Response {
	var req storeRequest
	if err := ctx.Request().Bind(&req); err != nil {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{"error": "isian tidak valid: " + err.Error()})
	}
	filter, err := jurnal.ParseRankFilter(req.Ranks)
	if err != nil {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{"error": err.Error()})
	}
	q := jurnal.Query{Topic: strings.TrimSpace(req.Topic), Target: req.Target, Ranks: filter, YearFrom: req.YearFrom, YearTo: req.YearTo, OnlyOA: req.OnlyOA}
	if err := q.Validate(); err != nil {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{"error": err.Error()})
	}
	search := models.Search{Topic: q.Topic, Target: q.Target, Ranks: filter.String(), YearFrom: q.YearFrom, YearTo: q.YearTo, OnlyOA: q.OnlyOA, Status: services.StatusWaiting}
	if err := facades.Orm().Query().Create(&search); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": err.Error()})
	}
	services.StartAsync(search)
	return ctx.Response().Json(http.StatusCreated, http.Json{"data": search})
}

// Show menampilkan satu pencarian beserta artikelnya.
func (r *SearchController) Show(ctx http.Context) http.Response {
	var search models.Search
	if err := facades.Orm().Query().FindOrFail(&search, ctx.Request().RouteInt("id")); err != nil {
		return ctx.Response().Json(http.StatusNotFound, http.Json{"error": "pencarian tidak ditemukan"})
	}
	var articles []models.Article
	_ = facades.Orm().Query().Where("search_id = ?", search.ID).OrderBy("id").Get(&articles)
	return ctx.Response().Success().Json(http.Json{"data": search, "articles": articles})
}

// Cancel menghentikan pencarian yang sedang berjalan.
func (r *SearchController) Cancel(ctx http.Context) http.Response {
	ok := services.Cancel(uint(ctx.Request().RouteInt("id")))
	return ctx.Response().Success().Json(http.Json{"cancelled": ok})
}

// Export mengunduh artikel satu pencarian sebagai BibTeX atau RIS.
func (r *SearchController) Export(ctx http.Context) http.Response {
	var search models.Search
	if err := facades.Orm().Query().FindOrFail(&search, ctx.Request().RouteInt("id")); err != nil {
		return ctx.Response().Json(http.StatusNotFound, http.Json{"error": "pencarian tidak ditemukan"})
	}
	var rows []models.Article
	_ = facades.Orm().Query().Where("search_id = ?", search.ID).OrderBy("id").Get(&rows)
	articles := make([]jurnal.Article, 0, len(rows))
	for _, row := range rows {
		articles = append(articles, row.ToJurnal())
	}
	var buf bytes.Buffer
	var ext, mime string
	switch ctx.Request().Route("format") {
	case "bibtex", "bib":
		ext, mime = "bib", "application/x-bibtex"
		_ = jurnal.WriteBibTeX(&buf, articles)
	case "ris":
		ext, mime = "ris", "application/x-research-info-systems"
		_ = jurnal.WriteRIS(&buf, articles)
	default:
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "format harus bibtex atau ris"})
	}
	name := fmt.Sprintf("cari-jurnal-%d-%s.%s", search.ID, slug(search.Topic), ext)
	ctx.Response().Header("Content-Disposition", `attachment; filename="`+name+`"`)
	return ctx.Response().Data(http.StatusOK, mime+"; charset=utf-8", buf.Bytes())
}

func slug(s string) string {
	words := strings.Fields(jurnal.TitleKey(s))
	if len(words) > 6 {
		words = words[:6]
	}
	if len(words) == 0 {
		return "hasil"
	}
	return strings.Join(words, "-")
}
