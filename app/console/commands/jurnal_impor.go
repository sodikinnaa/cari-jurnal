package commands

import (
	"fmt"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"github.com/sodikinnaa/cari-jurnal/app/services"
	"github.com/sodikinnaa/cari-jurnal/internal/datahome"
	"github.com/sodikinnaa/cari-jurnal/pkg/jurnal"
)

// JurnalImpor mengimpor daftar jurnal Scopus atau SINTA dari berkas CSV/XLSX.
type JurnalImpor struct{}

func (r *JurnalImpor) Signature() string { return "jurnal:impor" }

func (r *JurnalImpor) Description() string {
	return "Impor daftar jurnal Scopus (Scopus Source List), SJR (kuartil) atau SINTA dari berkas .csv/.xlsx"
}

func (r *JurnalImpor) Extend() command.Extend {
	return command.Extend{
		Category: "cari",
		Flags: []command.Flag{
			&command.StringFlag{Name: "berkas", Aliases: []string{"f"}, Usage: "path berkas .csv atau .xlsx", Required: true},
			&command.StringFlag{Name: "jenis", Aliases: []string{"j"}, Usage: "scopus, sinta, atau sjr (daftar SCImago dengan kuartil Q1-Q4)", Required: true},
		},
	}
}

func (r *JurnalImpor) Handle(ctx console.Context) error {
	if err := services.EnsureDatabase(); err != nil {
		return err
	}
	kind, err := jurnal.ParseListKind(ctx.Option("jenis"))
	if err != nil {
		ctx.Error(err.Error())
		return nil
	}
	berkas := datahome.Resolve(ctx.Option("berkas"))
	list, err := jurnal.ImportFile(berkas, kind)
	if err != nil {
		ctx.Error(err.Error())
		return nil
	}
	n, err := services.ImportJournals(list)
	if err != nil {
		return err
	}
	ctx.Info(fmt.Sprintf("%d ISSN diimpor dari %s", n, berkas))
	return nil
}
