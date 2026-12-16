package config

import (
	"github.com/goravel/framework/contracts/database/driver"
	sqlitefacades "github.com/goravel/sqlite/facades"

	"github.com/sodikinnaa/cari-jurnal/app/facades"
)

func init() {
	config := facades.Config()
	config.Add("database", map[string]any{
		// Cari Jurnal menyimpan semuanya di satu berkas SQLite di folder data
		// pemakai, jadi tidak perlu memasang server database apa pun.
		"default": config.Env("DB_CONNECTION", "sqlite"),
		"connections": map[string]any{
			"sqlite": map[string]any{
				"database": config.Env("DB_DATABASE", "cari-jurnal.db"),
				"prefix":   "",
				"singular": false,
				"via": func() (driver.Driver, error) {
					return sqlitefacades.Sqlite("sqlite")
				},
			},
		},
		"pool": map[string]any{
			"max_idle_conns":    2,
			"max_open_conns":    1,
			"conn_max_idletime": 3600,
			"conn_max_lifetime": 3600,
		},
		"slow_threshold": 500,
		"migrations": map[string]any{
			"table": "migrations",
		},
	})
}
