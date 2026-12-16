package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"github.com/sodikinnaa/cari-jurnal/app/facades"
)

// M20261217000001AddQuartileColumns menambah kuartil Scopus (SCImago).
type M20261217000001AddQuartileColumns struct{}

func (r *M20261217000001AddQuartileColumns) Signature() string {
	return "20261217000001_add_quartile_columns"
}

func (r *M20261217000001AddQuartileColumns) Up() error {
	for _, t := range []string{"journals", "articles"} {
		if facades.Schema().HasColumn(t, "quartile") {
			continue
		}
		if err := facades.Schema().Table(t, func(table schema.Blueprint) {
			table.Integer("quartile").Default(0)
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *M20261217000001AddQuartileColumns) Down() error {
	for _, t := range []string{"journals", "articles"} {
		if !facades.Schema().HasColumn(t, "quartile") {
			continue
		}
		if err := facades.Schema().Table(t, func(table schema.Blueprint) {
			table.DropColumn("quartile")
		}); err != nil {
			return err
		}
	}
	return nil
}
