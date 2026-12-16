package services

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/sodikinnaa/cari-jurnal/app/facades"
	"github.com/sodikinnaa/cari-jurnal/app/models"
	"github.com/sodikinnaa/cari-jurnal/pkg/jurnal"
)

// Status pencarian.
const (
	StatusWaiting   = "menunggu"
	StatusRunning   = "berjalan"
	StatusDone      = "selesai"
	StatusFailed    = "gagal"
	StatusCancelled = "dibatalkan"
)

var (
	runningMu sync.Mutex
	running   = map[uint]context.CancelFunc{}
)

// NewEngine menyusun mesin pencari dari konfigurasi (.env / variabel lingkungan).
func NewEngine(store jurnal.Store) *jurnal.Engine {
	cfg := facades.Config()
	client := jurnal.NewClient("")
	if mail := cfg.GetString("carijurnal.crossref_mailto"); mail != "" {
		client.UserAgent += " mailto:" + mail
	}
	client.PerHost = time.Duration(cfg.GetInt("carijurnal.per_host_delay_ms", 1000)) * time.Millisecond

	verifier := &jurnal.Verifier{Index: JournalStore{}}
	if cfg.GetBool("carijurnal.sinta_online", true) {
		verifier.Sinta = &jurnal.SintaWeb{Client: client}
	}
	e := &jurnal.Engine{
		Crossref:    &jurnal.Crossref{Client: client, Mailto: cfg.GetString("carijurnal.crossref_mailto"), BaseURL: cfg.GetString("carijurnal.crossref_api_url")},
		OpenAlex:    &jurnal.OpenAlex{Client: client, APIKey: cfg.GetString("carijurnal.openalex_api_key")},
		Client:      client,
		Verifier:    verifier,
		Store:       store,
		MaxRequests: cfg.GetInt("carijurnal.max_requests", 200),
	}
	if key := cfg.GetString("carijurnal.brave_api_key"); key != "" {
		e.Web = append(e.Web, &jurnal.Brave{Client: client, APIKey: key})
	}
	if u := cfg.GetString("carijurnal.searxng_url"); u != "" {
		e.Web = append(e.Web, &jurnal.SearXNG{Client: client, BaseURL: u})
	}
	return e
}

// QueryOf mengubah model Search menjadi jurnal.Query.
func QueryOf(s models.Search) (jurnal.Query, error) {
	f, err := jurnal.ParseRankFilter(s.Ranks)
	if err != nil {
		return jurnal.Query{}, err
	}
	return jurnal.Query{Topic: s.Topic, Target: s.Target, Ranks: f, YearFrom: s.YearFrom, YearTo: s.YearTo, OnlyOA: s.OnlyOA}, nil
}

// Run menjalankan satu pencarian sampai selesai (dipakai web dan CLI).
// emit boleh nil.
func Run(ctx context.Context, search *models.Search, emit func(jurnal.Event)) error {
	q, err := QueryOf(*search)
	if err != nil {
		return err
	}
	var mu sync.Mutex
	var lines []string
	logLine := func(s string) {
		mu.Lock()
		defer mu.Unlock()
		lines = append(lines, time.Now().Format("15:04:05")+" "+s)
		if len(lines) > 300 {
			lines = lines[len(lines)-300:]
		}
	}
	store := &ArticleStore{SearchID: search.ID, OnWarn: logLine}
	if facades.Config().GetBool("carijurnal.download_pdf", true) {
		store.PDF = &jurnal.PDFDownloader{Client: jurnal.NewClient(""), Dir: PDFDir()}
	}
	engine := NewEngine(store)

	search.Status = StatusRunning
	_ = facades.Orm().Query().Save(search)
	lastSave := time.Now()

	found, runErr := engine.Run(ctx, q, func(ev jurnal.Event) {
		switch ev.Kind {
		case jurnal.EventFound:
			logLine(fmt.Sprintf("[%d/%d] %s", ev.Found, ev.Target, ev.Message))
		default:
			logLine(ev.Message)
		}
		if emit != nil {
			emit(ev)
		}
		if time.Since(lastSave) > time.Second || ev.Kind == jurnal.EventDone {
			mu.Lock()
			search.Log = strings.Join(lines, "\n")
			mu.Unlock()
			search.Found = ev.Found
			search.Message = ev.Message
			_ = facades.Orm().Query().Save(search)
			lastSave = time.Now()
		}
	})
	search.Found = found
	mu.Lock()
	search.Log = strings.Join(lines, "\n")
	mu.Unlock()
	switch {
	case ctx.Err() != nil:
		search.Status = StatusCancelled
		search.Message = fmt.Sprintf("Dibatalkan setelah %d artikel", found)
	case runErr != nil:
		search.Status = StatusFailed
		search.Message = runErr.Error()
	default:
		search.Status = StatusDone
	}
	return facades.Orm().Query().Save(search)
}

// StartAsync menjalankan pencarian di latar belakang (dipakai UI web).
func StartAsync(search models.Search) {
	ctx, cancel := context.WithCancel(context.Background())
	runningMu.Lock()
	running[search.ID] = cancel
	runningMu.Unlock()
	go func() {
		defer func() {
			runningMu.Lock()
			delete(running, search.ID)
			runningMu.Unlock()
			cancel()
		}()
		s := search
		if err := Run(ctx, &s, nil); err != nil {
			facades.Log().Errorf("pencarian %d gagal: %v", s.ID, err)
		}
	}()
}

// Cancel menghentikan pencarian yang sedang berjalan.
func Cancel(id uint) bool {
	runningMu.Lock()
	defer runningMu.Unlock()
	if c, ok := running[id]; ok {
		c()
		return true
	}
	return false
}

// MarkInterrupted menandai pencarian yang terputus karena aplikasi ditutup.
func MarkInterrupted() {
	_, _ = facades.Orm().Query().Model(&models.Search{}).
		Where("status IN ?", []string{StatusRunning, StatusWaiting}).
		Update("status", StatusCancelled)
}
