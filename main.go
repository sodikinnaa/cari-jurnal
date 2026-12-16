package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/sodikinnaa/cari-jurnal/app/facades"
	"github.com/sodikinnaa/cari-jurnal/app/services"
	"github.com/sodikinnaa/cari-jurnal/bootstrap"
)

func main() {
	app := bootstrap.Boot()

	isArtisan := len(os.Args) > 1 && os.Args[1] == "artisan"
	if !isArtisan {
		// Siapkan tabel database secara otomatis saat aplikasi dibuka.
		if err := facades.Artisan().Call("migrate"); err != nil {
			fmt.Fprintln(os.Stderr, "migrasi database gagal:", err)
		}
		services.MarkInterrupted()
		url := fmt.Sprintf("http://%s:%s", facades.Config().GetString("http.host"), facades.Config().GetString("http.port"))
		fmt.Println("Cari Jurnal berjalan di", url)
		fmt.Println("Folder data:", services.DataDir())
		fmt.Println("Tekan Ctrl+C untuk berhenti.")
		if facades.Config().GetBool("carijurnal.open_browser", true) {
			go func() {
				time.Sleep(1500 * time.Millisecond)
				openBrowser(url)
			}()
		}
	}

	app.Start()
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
