// Icon writes assets/icon.png.
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/Pleasurecruise/purrch/app/assets"
)

func main() {
	png, err := assets.AppIcon()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("assets", "icon.png"), png, 0o644); err != nil {
		log.Fatal(err)
	}
}
