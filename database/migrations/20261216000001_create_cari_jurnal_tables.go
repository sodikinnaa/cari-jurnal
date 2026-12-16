package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"github.com/sodikinnaa/cari-jurnal/app/facades"
)

type M20261216000001CreateCariJurnalTables struct{}

func (r *M20261216000001CreateCariJurnalTables) Signature() string {
	return "20261216000001_create_cari_jurnal_tables"
}

func (r *M20261216000001CreateCariJurnalTables) Up() error {
	if !facades.Schema().HasTable("searches") {
		if err := facades.Schema().Create("searches", func(table schema.Blueprint) {
			table.ID()
			table.String("topic")
			table.Integer("target")
			table.String("ranks").Default("")
			table.Integer("year_from").Default(0)
			table.Integer("year_to").Default(0)
			table.Boolean("only_oa").Default(false)
			table.String("status").Default("menunggu")
			table.Integer("found").Default(0)
			table.Text("message").Nullable()
			table.LongText("log").Nullable()
			table.Timestamps()
		}); err != nil {
			return err
		}
	}
	if !facades.Schema().HasTable("articles") {
		if err := facades.Schema().Create("articles", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("search_id")
			table.String("doi").Default("")
			table.String("title_key").Default("")
			table.Text("title")
			table.Text("authors").Nullable()
			table.Integer("year").Default(0)
			table.String("journal").Default("")
			table.String("issn").Default("")
			table.String("publisher").Default("")
			table.String("volume").Default("")
			table.String("issue").Default("")
			table.String("pages").Default("")
			table.LongText("abstract").Nullable()
			table.Text("url").Nullable()
			table.Text("pdf_url").Nullable()
			table.Text("pdf_path").Nullable()
			table.Boolean("is_oa").Default(false)
			table.String("source").Default("")
			table.Integer("sinta").Default(0)
			table.Boolean("scopus").Default(false)
			table.Timestamps()
			table.Index("search_id")
			table.Index("doi")
			table.Index("title_key")
		}); err != nil {
			return err
		}
	}
	if !facades.Schema().HasTable("journals") {
		if err := facades.Schema().Create("journals", func(table schema.Blueprint) {
			table.ID()
			table.String("issn")
			table.String("name").Default("")
			table.Integer("sinta").Default(0)
			table.Boolean("scopus").Default(false)
			table.String("origin").Default("")
			table.Timestamps()
			table.Unique("issn")
			table.Index("sinta")
			table.Index("scopus")
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *M20261216000001CreateCariJurnalTables) Down() error {
	for _, t := range []string{"articles", "searches", "journals"} {
		if err := facades.Schema().DropIfExists(t); err != nil {
			return err
		}
	}
	return nil
}
