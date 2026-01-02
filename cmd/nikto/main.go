package main

import (
	"fmt"
	"os"

	"github.com/seaung/nikto-go/internal/cli"
	_ "github.com/seaung/nikto-go/plugins"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
