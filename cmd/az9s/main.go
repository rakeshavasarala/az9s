package main

import (
	"fmt"
	"os"

	"github.com/rakeshavasarala/az9s/internal/app"
)

func main() {
	if err := app.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
