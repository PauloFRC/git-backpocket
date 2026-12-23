package main

import (
	"os"

	"github.com/PauloFRC/git-backpocket/internal/app"
)

func main() {
	os.Exit(app.Run(os.Args[1:], os.Stdout, os.Stderr))
}
