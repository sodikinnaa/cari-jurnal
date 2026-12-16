package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"github.com/sodikinnaa/cari-jurnal/app/facades"
	"github.com/sodikinnaa/cari-jurnal/app/models"
	"github.com/sodikinnaa/cari-jurnal/app/services"
	"github.com/sodikinnaa/cari-jurnal/pkg/jurnal"
)

// CariJurnal menjalankan pencarian dari terminal, tanpa membuka browser.
type CariJurnal struct{}

func (r *CariJurnal) Signature() string { return "cari:jurnal" }

func (r *CariJurnal) Description() string {
	return "Cari artikel jurnal SINTA/Scopus dari terminal lalu ekspor ke BibTeX dan RIS"
}

func (r *CariJurnal) Extend() command.Extend {
	return command.Extend{
		Category: "cari",
		Flags: []command.Flag{
			&command.StringFlag{Name: "topik", Aliases: []string{"t"}, Usage: "topik atau kata kunci", Required: true},
			&command.IntFlag{Name: "jumlah", Aliases: []string{"n"}, Usage: "jumlah artikel yang dicari", Value: 20},
			&command.StringFlag{Name: "jenis", Aliases: []string{"j"}, Usage: "misalnya scopus,sinta1-3 (kosong = SINTA/Scopus apa pun)"},
			&command.IntFlag{Name: "dari", Usage: "tahun terbit paling awal"},
			&command.IntFlag{Name: "sampai", Usage: "tahun terbit paling akhir"},
			&command.BoolFlag{Name: "oa", Usage: "hanya artikel open access"},
		},
	}
}

func (r *CariJurnal) Handle(ctx console.Context) error {
	if err := services.EnsureDatabase(); err != nil {
		return err
	}
	filter, err := jurnal.ParseRankFilter(ctx.Option("jenis"))
	if err != nil {
		ctx.Error(err.Error())
		return nil
	}
	search := models.Search{
		Topic: strings.TrimSpace(ctx.Option("topik")), Target: ctx.OptionInt("jumlah"), Ranks: filter.String(),
		YearFrom: ctx.OptionInt("dari"), YearTo: ctx.OptionInt("sampai"), OnlyOA: ctx.OptionBool("oa"),
		Status: services.StatusWaiting,
	}
	q, _ := services.QueryOf(search)
	if err := q.Validate(); err != nil {
		ctx.Error(err.Error())
		return nil
	}
	if err := facades.Orm().Query().Create(&search); err != nil {
		return err
	}
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	err = services.Run(runCtx, &search, func(ev jurnal.Event) {
		switch ev.Kind {
		case jurnal.EventFound:
			ctx.Line(fmt.Sprintf("[%d/%d] %s (%s)", ev.Found, ev.Target, ev.Message, ev.Article.Rank.Label()))
		case jurnal.EventWarn:
			ctx.Comment(ev.Message)
		default:
			ctx.Info(ev.Message)
		}
	})
	if err != nil {
		return err
	}
	var rows []models.Article
	_ = facades.Orm().Query().Where("search_id = ?", search.ID).OrderBy("id").Get(&rows)
	articles := make([]jurnal.Article, 0, len(rows))
	for _, row := range rows {
		articles = append(articles, row.ToJurnal())
	}
	if err := os.MkdirAll(services.ExportDir(), 0o755); err != nil {
		return err
	}
	base := filepath.Join(services.ExportDir(), fmt.Sprintf("pencarian-%d", search.ID))
	for ext, write := range map[string]func(*os.File) error{
		".bib": func(f *os.File) error { return jurnal.WriteBibTeX(f, articles) },
		".ris": func(f *os.File) error { return jurnal.WriteRIS(f, articles) },
	} {
		f, err := os.Create(base + ext)
		if err != nil {
			return err
		}
		if err := write(f); err != nil {
			f.Close()
			return err
		}
		f.Close()
	}
	ctx.Info(fmt.Sprintf("Hasil diekspor ke %s.bib dan %s.ris", base, base))
	ctx.Info("PDF open access ada di " + services.PDFDir())
	return nil
}
