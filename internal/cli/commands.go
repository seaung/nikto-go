package cli

import (
	"fmt"
	"strings"

	"github.com/seaung/nikto-go/internal/core"
	"github.com/seaung/nikto-go/internal/database"
	"github.com/seaung/nikto-go/internal/plugin"
	"github.com/seaung/nikto-go/internal/types"
)

func (cli *InteractiveCLI) runScan(args []string) error {
	if len(args) == 0 {
		if len(cli.scanner.Targets) == 0 {
			return fmt.Errorf("no targets specified. Use 'target add <target>' first")
		}
	} else {
		targets, err := core.ParseTargets(args[0], "80,443", false, "")
		if err != nil {
			return fmt.Errorf("failed to parse targets: %w", err)
		}
		cli.scanner.Targets = targets
	}

	fmt.Printf("Starting scan for %d target(s)...\n", len(cli.scanner.Targets))

	if err := cli.scanner.Scan(); err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	cli.scanner.PrintResults()
	return nil
}

func (cli *InteractiveCLI) handlePluginCommand(args []string) error {
	if len(args) == 0 {
		return cli.listPlugins()
	}

	command := strings.ToLower(args[0])

	switch command {
	case "list":
		return cli.listPlugins()
	case "enable":
		if len(args) < 2 {
			return fmt.Errorf("usage: plugin enable <name>")
		}
		return cli.enablePlugin(args[1])
	case "disable":
		if len(args) < 2 {
			return fmt.Errorf("usage: plugin disable <name>")
		}
		return cli.disablePlugin(args[1])
	case "search":
		if len(args) < 2 {
			return fmt.Errorf("usage: plugin search <query>")
		}
		return cli.searchPlugins(strings.Join(args[1:], " "))
	case "run":
		if len(args) < 2 {
			return fmt.Errorf("usage: plugin run <name>")
		}
		return cli.runPlugin(args[1])
	case "run-all":
		return cli.runAllPlugins()
	default:
		return fmt.Errorf("unknown plugin command: %s", command)
	}
}

func (cli *InteractiveCLI) listPlugins() error {
	plugins := cli.plugins

	fmt.Printf("\nAvailable Plugins (%d):\n", len(plugins))
	fmt.Println(strings.Repeat("-", 80))

	for _, p := range plugins {
		status := "disabled"
		if p.Enabled {
			status = "enabled"
		}
		fmt.Printf("  %-20s %-10s %s\n", p.Name, status, p.FullName)
		fmt.Printf("  %-20s %-10s %s\n", "", "", p.Description)
		fmt.Printf("  %-20s %-10s Author: %s\n", "", "", p.Author)
		fmt.Println()
	}

	return nil
}

func (cli *InteractiveCLI) enablePlugin(name string) error {
	registry := plugin.GetRegistry()
	if err := registry.Enable(name); err != nil {
		return fmt.Errorf("failed to enable plugin '%s': %w", name, err)
	}

	fmt.Printf("Plugin '%s' enabled\n", name)
	return nil
}

func (cli *InteractiveCLI) disablePlugin(name string) error {
	registry := plugin.GetRegistry()
	if err := registry.Disable(name); err != nil {
		return fmt.Errorf("failed to disable plugin '%s': %w", name, err)
	}

	fmt.Printf("Plugin '%s' disabled\n", name)
	return nil
}

func (cli *InteractiveCLI) searchPlugins(query string) error {
	registry := plugin.GetRegistry()
	results := registry.Search(query)

	if len(results) == 0 {
		fmt.Printf("No plugins found matching '%s'\n", query)
		return nil
	}

	fmt.Printf("\nFound %d plugin(s) matching '%s':\n", len(results), query)
	fmt.Println(strings.Repeat("-", 80))

	for _, p := range results {
		status := "disabled"
		if p.Enabled {
			status = "enabled"
		}
		fmt.Printf("  %-20s %-10s %s\n", p.Name, status, p.FullName)
		fmt.Printf("  %-20s %-10s %s\n", "", "", p.Description)
		fmt.Println()
	}

	return nil
}

func (cli *InteractiveCLI) runPlugin(name string) error {
	registry := plugin.GetRegistry()
	p, ok := registry.Get(name)
	if !ok {
		return fmt.Errorf("plugin '%s' not found", name)
	}

	if len(cli.scanner.Targets) == 0 {
		return fmt.Errorf("no targets specified. Use 'target add <target>' first")
	}

	fmt.Printf("Running plugin '%s' on %d target(s)...\n", p.FullName, len(cli.scanner.Targets))

	for _, target := range cli.scanner.Targets {
		if err := p.Execute(target, cli.scanner.HTTPClient, nil); err != nil {
			fmt.Printf("Error running plugin on %s: %v\n", target.GetDisplayName(), err)
		}
	}

	return nil
}

func (cli *InteractiveCLI) runAllPlugins() error {
	registry := plugin.GetRegistry()
	plugins := registry.GetAll()

	var enabledPlugins []*plugin.Plugin
	for _, p := range plugins {
		if p.Enabled {
			enabledPlugins = append(enabledPlugins, p)
		}
	}

	if len(enabledPlugins) == 0 {
		return fmt.Errorf("no plugins enabled. Use 'plugin enable <name>' to enable plugins")
	}

	if len(cli.scanner.Targets) == 0 {
		return fmt.Errorf("no targets specified. Use 'target add <target>' first")
	}

	fmt.Printf("Running %d enabled plugin(s) on %d target(s)...\n", len(enabledPlugins), len(cli.scanner.Targets))

	for _, target := range cli.scanner.Targets {
		for _, p := range enabledPlugins {
			if err := p.Execute(target, cli.scanner.HTTPClient, nil); err != nil {
				fmt.Printf("Error running plugin '%s' on %s: %v\n", p.Name, target.GetDisplayName(), err)
			}
		}
	}

	return nil
}

func (cli *InteractiveCLI) handleTargetCommand(args []string) error {
	if len(args) == 0 {
		return cli.listTargets()
	}

	command := strings.ToLower(args[0])

	switch command {
	case "list":
		return cli.listTargets()
	case "add":
		if len(args) < 2 {
			return fmt.Errorf("usage: target add <target>")
		}
		return cli.addTarget(args[1])
	case "remove":
		if len(args) < 2 {
			return fmt.Errorf("usage: target remove <target>")
		}
		return cli.removeTarget(args[1])
	default:
		return fmt.Errorf("unknown target command: %s", command)
	}
}

func (cli *InteractiveCLI) listTargets() error {
	if len(cli.scanner.Targets) == 0 {
		fmt.Println("No targets configured")
		return nil
	}

	fmt.Printf("\nCurrent Targets (%d):\n", len(cli.scanner.Targets))
	fmt.Println(strings.Repeat("-", 80))

	for _, t := range cli.scanner.Targets {
		status := "ready"
		if !t.Test {
			status = "error"
		}
		fmt.Printf("  %-30s %-10s %s\n", t.GetDisplayName(), status, t.IP)
	}

	return nil
}

func (cli *InteractiveCLI) addTarget(targetStr string) error {
	targets, err := core.ParseTargets(targetStr, "80,443", false, "")
	if err != nil {
		return fmt.Errorf("failed to parse target: %w", err)
	}

	cli.scanner.Targets = append(cli.scanner.Targets, targets...)
	fmt.Printf("Added %d target(s)\n", len(targets))
	return nil
}

func (cli *InteractiveCLI) removeTarget(targetStr string) error {
	var newTargets []*types.Target
	removed := 0

	for _, t := range cli.scanner.Targets {
		if t.GetDisplayName() != targetStr {
			newTargets = append(newTargets, t)
		} else {
			removed++
		}
	}

	if removed == 0 {
		return fmt.Errorf("target '%s' not found", targetStr)
	}

	cli.scanner.Targets = newTargets
	fmt.Printf("Removed %d target(s)\n", removed)
	return nil
}

func (cli *InteractiveCLI) handleListCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: list <tests|plugins|targets>")
	}

	switch strings.ToLower(args[0]) {
	case "tests":
		return cli.listTests()
	case "plugins":
		return cli.listPlugins()
	case "targets":
		return cli.listTargets()
	default:
		return fmt.Errorf("unknown list type: %s", args[0])
	}
}

func (cli *InteractiveCLI) listTests() error {
	tests, err := cli.scanner.LoadTests()
	if err != nil {
		return fmt.Errorf("failed to load tests: %w", err)
	}

	fmt.Printf("\nAvailable Tests (%d):\n", len(tests))
	fmt.Println(strings.Repeat("-", 80))

	for i, test := range tests {
		if i >= 20 {
			fmt.Printf("... and %d more tests\n", len(tests)-20)
			break
		}
		fmt.Printf("  %-10s %-30s %s\n", test.ID, test.URI, test.Summary)
	}

	return nil
}

func (cli *InteractiveCLI) handleSearchCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: search <tests|plugins> <query>")
	}

	switch strings.ToLower(args[0]) {
	case "tests":
		if len(args) < 2 {
			return fmt.Errorf("usage: search tests <query>")
		}
		return cli.searchTests(strings.Join(args[1:], " "))
	case "plugins":
		if len(args) < 2 {
			return fmt.Errorf("usage: search plugins <query>")
		}
		return cli.searchPlugins(strings.Join(args[1:], " "))
	default:
		return fmt.Errorf("unknown search type: %s", args[0])
	}
}

func (cli *InteractiveCLI) searchTests(query string) error {
	tests, err := cli.scanner.LoadTests()
	if err != nil {
		return fmt.Errorf("failed to load tests: %w", err)
	}

	results := database.SearchTests(tests, query)

	if len(results) == 0 {
		fmt.Printf("No tests found matching '%s'\n", query)
		return nil
	}

	fmt.Printf("\nFound %d test(s) matching '%s':\n", len(results), query)
	fmt.Println(strings.Repeat("-", 80))

	for _, test := range results {
		fmt.Printf("  %-10s %-30s %s\n", test.ID, test.URI, test.Summary)
	}

	return nil
}

func (cli *InteractiveCLI) handleSetCommand(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: set <key> <value>")
	}

	key := strings.ToLower(args[0])
	value := strings.Join(args[1:], " ")

	switch key {
	case "useragent":
		core.ConfigFile.UserAgent = value
	case "maxfailures":
		fmt.Sscanf(value, "%d", &core.ConfigFile.MaxFailures)
	case "verbose":
		cli.scanner.Verbose = strings.ToLower(value) == "true" || value == "1"
	case "debug":
		cli.scanner.Debug = strings.ToLower(value) == "true" || value == "1"
	default:
		return fmt.Errorf("unknown configuration key: %s", key)
	}

	fmt.Printf("Set %s = %s\n", key, value)
	return nil
}

func (cli *InteractiveCLI) handleShowCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: show <key>")
	}

	key := strings.ToLower(args[0])

	switch key {
	case "useragent":
		fmt.Printf("User-Agent: %s\n", core.ConfigFile.UserAgent)
	case "maxfailures":
		fmt.Printf("Max Failures: %d\n", core.ConfigFile.MaxFailures)
	case "verbose":
		fmt.Printf("Verbose: %v\n", cli.scanner.Verbose)
	case "debug":
		fmt.Printf("Debug: %v\n", cli.scanner.Debug)
	default:
		return fmt.Errorf("unknown configuration key: %s", key)
	}

	return nil
}
