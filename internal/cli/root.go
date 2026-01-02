package cli

import (
	"fmt"
	"os"

	"github.com/seaung/nikto-go/internal/core"
	"github.com/seaung/nikto-go/internal/plugin"
	"github.com/seaung/nikto-go/internal/types"
)

var (
	interactiveMode bool
	scanner         *core.Scanner
	plugins         []*plugin.Plugin
)

func Execute() error {
	if err := core.LoadConfig(""); err != nil {
		fmt.Printf("Warning: failed to load config: %v\n", err)
	}

	if err := core.SetupDirs(); err != nil {
		return fmt.Errorf("failed to setup directories: %w", err)
	}

	if len(os.Args) > 1 && os.Args[1] == "interactive" {
		return runInteractiveMode()
	}

	return runCommandMode()
}

func runInteractiveMode() error {
	httpClient := core.NewHTTPClient(core.ConfigFile.UserAgent, nil)
	targets := make([]*types.Target, 0)
	scanner = core.NewScanner(targets, nil, httpClient)

	loader := plugin.NewLoader(core.ConfigFile.PluginDir)
	if err := loader.LoadAll(); err != nil {
		return fmt.Errorf("failed to load plugins: %w", err)
	}

	plugins = loader.ListPlugins()

	cli := NewInteractiveCLI(scanner, plugins)
	return cli.Run()
}

func runCommandMode() error {
	if len(os.Args) < 2 {
		fmt.Println("Nikto-Go v" + core.AppVars.Version)
		fmt.Println("Usage: nikto-go interactive")
		fmt.Println("       nikto-go scan <target>")
		fmt.Println("       nikto-go plugin list")
		fmt.Println()
		fmt.Println("Run 'nikto-go interactive' for interactive mode with smart completion")
		return nil
	}

	command := os.Args[1]

	switch command {
	case "scan":
		if len(os.Args) < 3 {
			return fmt.Errorf("usage: nikto-go scan <target>")
		}
		return runScanCommand(os.Args[2])

	case "plugin":
		if len(os.Args) < 3 {
			return fmt.Errorf("usage: nikto-go plugin list")
		}
		if os.Args[2] == "list" {
			return runPluginListCommand()
		}
		return fmt.Errorf("unknown plugin command: %s", os.Args[2])

	default:
		fmt.Println("Nikto-Go v" + core.AppVars.Version)
		fmt.Println("Usage: nikto-go interactive")
		fmt.Println("       nikto-go scan <target>")
		fmt.Println("       nikto-go plugin list")
		fmt.Println()
		fmt.Println("Run 'nikto-go interactive' for interactive mode with smart completion")
		return nil
	}
}

func runScanCommand(targetStr string) error {
	httpClient := core.NewHTTPClient(core.ConfigFile.UserAgent, nil)
	targets, err := core.ParseTargets(targetStr, "80,443", false, "")
	if err != nil {
		return fmt.Errorf("failed to parse targets: %w", err)
	}

	scanner := core.NewScanner(targets, nil, httpClient)

	loader := plugin.NewLoader(core.ConfigFile.PluginDir)
	if err := loader.LoadAll(); err != nil {
		return fmt.Errorf("failed to load plugins: %w", err)
	}

	plugins := loader.ListPlugins()
	for _, p := range plugins {
		p.Enabled = true
	}

	fmt.Printf("Starting scan for %d target(s)...\n", len(targets))

	if err := scanner.Scan(); err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	scanner.PrintResults()
	return nil
}

func runPluginListCommand() error {
	loader := plugin.NewLoader(core.ConfigFile.PluginDir)
	if err := loader.LoadAll(); err != nil {
		return fmt.Errorf("failed to load plugins: %w", err)
	}

	plugins := loader.ListPlugins()

	fmt.Println("Available plugins:")
	fmt.Println()
	for _, p := range plugins {
		status := "enabled"
		if !p.Enabled {
			status = "disabled"
		}
		fmt.Printf("  [%s] %s - %s\n", status, p.Name, p.FullName)
		fmt.Printf("        Author: %s\n", p.Author)
		fmt.Printf("        Description: %s\n", p.Description)
		fmt.Println()
	}

	return nil
}
