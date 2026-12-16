package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"github.com/sodikinnaa/cari-jurnal/app/services"
)

// CekSumber mencoba setiap sumber data dari jaringan komputer ini.
type CekSumber struct{}

func (r *CekSumber) Signature() string { return "cek:sumber" }

func (r *CekSumber) Description() string {
	return "Cek sumber data mana yang bisa dijangkau dari jaringan ini (Crossref, OpenAlex, Unpaywall, SINTA, Garuda, SearXNG, Brave)"
}

func (r *CekSumber) Extend() command.Extend {
	return command.Extend{
		Category: "cari",
		Flags: []command.Flag{
			&command.BoolFlag{Name: "wajib-ok", Usage: "keluar dengan galat bila ada sumber aktif yang gagal"},
		},
	}
}

func (r *CekSumber) Handle(ctx console.Context) error {
	failed := 0
	for _, c := range services.CheckSources(context.Background()) {
		mark := "OK      "
		switch c.Status {
		case "gagal":
			mark = "GAGAL   "
			failed++
		case "dilewati":
			mark = "DILEWATI"
		}
		line := fmt.Sprintf("%s %-12s %s", mark, c.Name, c.Detail)
		if c.Elapsed != "" {
			line += " (" + c.Elapsed + ")"
		}
		fmt.Println(strings.TrimSpace(line))
	}
	if failed > 0 && ctx.OptionBool("wajib-ok") {
		return fmt.Errorf("%d sumber gagal", failed)
	}
	return nil
}
