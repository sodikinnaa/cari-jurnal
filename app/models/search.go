package models

import "github.com/goravel/framework/database/orm"

// Search adalah satu permintaan pencarian dari pemakai.
type Search struct {
	orm.Model
	Topic    string `json:"topic"`
	Target   int    `json:"target"`
	Ranks    string `json:"ranks"` // misalnya "scopus,sinta1,sinta2"
	YearFrom int    `json:"year_from"`
	YearTo   int    `json:"year_to"`
	OnlyOA   bool   `json:"only_oa"`
	// Status: menunggu, berjalan, selesai, gagal, dibatalkan.
	Status  string `json:"status"`
	Found   int    `json:"found"`
	Message string `json:"message"`
	// Log berisi catatan kemajuan terakhir, satu baris per kejadian.
	Log string `json:"log"`
}
