package models

import "github.com/goravel/framework/database/orm"

// Journal adalah data peringkat satu ISSN (dari daftar yang diimpor atau cek SINTA).
type Journal struct {
	orm.Model
	Issn     string `json:"issn"`
	Name     string `json:"name"`
	Sinta    int    `json:"sinta"`
	Scopus   bool   `json:"scopus"`
	Quartile int    `json:"quartile"`
	Origin   string `json:"origin"`
}
