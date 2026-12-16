package bootstrap

import (
	"github.com/goravel/framework/contracts/database/schema"

	"github.com/sodikinnaa/cari-jurnal/database/migrations"
)

func Migrations() []schema.Migration {
	return []schema.Migration{
		&migrations.M20261216000001CreateCariJurnalTables{},
		&migrations.M20261217000001AddQuartileColumns{},
	}
}
