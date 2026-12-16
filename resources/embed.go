// Package resources menyematkan tampilan web ke dalam executable,
// sehingga Cari Jurnal cukup dibagikan sebagai satu berkas.
package resources

import _ "embed"

//go:embed ui/index.html
var IndexHTML []byte
