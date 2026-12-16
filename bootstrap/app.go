package bootstrap

import (
	"github.com/goravel/framework/contracts/console"
	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/foundation"

	"github.com/sodikinnaa/cari-jurnal/app/console/commands"
	"github.com/sodikinnaa/cari-jurnal/config"
	"github.com/sodikinnaa/cari-jurnal/routes"
)

func Boot() contractsfoundation.Application {
	return foundation.Setup().
		WithMigrations(Migrations).
		WithRouting(func() {
			routes.Web()
		}).
		WithCommands(func() []console.Command {
			return []console.Command{
				&commands.CariJurnal{},
				&commands.JurnalImpor{},
				&commands.CekSumber{},
			}
		}).
		WithProviders(Providers).
		WithConfig(config.Boot).
		Create()
}
