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

// NewClient membuat klien HTTP sesuai pengaturan (jeda per situs, email Crossref).
func NewClient() *jurnal.Client {
	client := jurnal.NewClient("")
	if mail := SettingString("crossref_mailto"); mail != "" {
		client.UserAgent += " mailto:" + mail
	}
	delay := SettingInt("per_host_delay_ms", 1000)
	if delay < 500 {
		delay = 500
	}
	client.PerHost = time.Duration(delay) * time.Millisecond
	return client
}

// UnpaywallEmail mengembalikan email untuk Unpaywall (kosong = tidak dipakai).
func UnpaywallEmail() string {
	if e := SettingString("unpaywall_email"); e != "" {
		return e
	}
	return SettingString("crossref_mailto")
}

// Sources menyusun sumber data dari pengaturan. warn boleh nil.
func Sources(client *jurnal.Client, store jurnal.Store, warn func(string)) (*jurnal.Engine, *jurnal.SintaWeb, *jurnal.Garuda) {
	verifier := &jurnal.Verifier{Index: JournalStore{}, OnWarn: warn}
	var sinta *jurnal.SintaWeb
	if SettingBool("sinta_online", true) {
		sinta = &jurnal.SintaWeb{Client: client}
		verifier.Sinta = sinta
	}
	e := &jurnal.Engine{
		Crossref:    &jurnal.Crossref{Client: client, Mailto: SettingString("crossref_mailto"), BaseURL: SettingString("crossref_api_url")},
		Client:      client,
		Verifier:    verifier,
		Store:       store,
		MaxRequests: SettingInt("max_requests", 200),
	}
	if key := SettingString("openalex_api_key"); key != "" {
		e.OpenAlex = &jurnal.OpenAlex{Client: client, APIKey: key}
	}
	if mail := UnpaywallEmail(); mail != "" {
		e.Unpaywall = &jurnal.Unpaywall{Client: client, Email: mail, BaseURL: SettingString("unpaywall_api_url")}
	}
	var garuda *jurnal.Garuda
	if SettingBool("garuda", true) {
		garuda = &jurnal.Garuda{Client: client, BaseURL: SettingString("garuda_url")}
		e.Web = append(e.Web, garuda)
	}
	if u := SettingString("searxng_url"); u != "" {
		e.Web = append(e.Web, &jurnal.SearXNG{Client: client, BaseURL: u})
	}
	if key := SettingString("brave_api_key"); key != "" {
		e.Web = append(e.Web, &jurnal.Brave{Client: client, APIKey: key})
	}
	return e, sinta, garuda
}

// NewEngine menyusun mesin pencari dari pengaturan (halaman Pengaturan, lalu .env).
func NewEngine(store jurnal.Store, warn func(string)) *jurnal.Engine {
	e, _, _ := Sources(NewClient(), store, warn)
	return e
}

// CheckSources mencoba setiap sumber dari jaringan komputer ini.
func CheckSources(ctx context.Context) []jurnal.SourceCheck {
	e, sinta, garuda := Sources(NewClient(), nil, nil)
	if e.Verifier != nil {
		e.Verifier.Sinta = nil
	}
	if sinta == nil {
		// Tetap dicoba supaya pemakai tahu apakah situs SINTA bisa dijangkau.
		sinta = &jurnal.SintaWeb{Client: e.Client}
	}
	return jurnal.CheckSources(ctx, e, sinta, garuda)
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
	warn := func(msg string) {
		logLine(msg)
		if emit != nil {
			emit(jurnal.Event{Kind: jurnal.EventWarn, Message: msg})
		}
	}
	store := &ArticleStore{SearchID: search.ID, OnWarn: warn}
	engine := NewEngine(store, warn)
	if SettingBool("download_pdf", true) {
		store.PDF = &jurnal.PDFDownloader{Client: jurnal.NewClient(""), Dir: PDFDir(), Unpaywall: engine.Unpaywall}
	}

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
