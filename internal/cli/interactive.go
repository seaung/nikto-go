package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/seaung/nikto-go/internal/core"
	"github.com/seaung/nikto-go/internal/plugin"

	"github.com/chzyer/readline"
)

type InteractiveCLI struct {
	scanner  *core.Scanner
	plugins  []*plugin.Plugin
	readline *readline.Instance
	running  bool
}

func NewInteractiveCLI(scanner *core.Scanner, plugins []*plugin.Plugin) *InteractiveCLI {
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "nikto> ",
		HistoryFile:     ".nikto_history",
		AutoComplete:    NewCompleter(),
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		fmt.Printf("Failed to create readline: %v\n", err)
		os.Exit(1)
	}

	return &InteractiveCLI{
		scanner:  scanner,
		plugins:  plugins,
		readline: rl,
		running:  true,
	}
}

func (cli *InteractiveCLI) Run() error {
	fmt.Println("Nikto-Go Interactive Mode")
	fmt.Println("Type 'help' for available commands")
	fmt.Println("Type 'exit' or press Ctrl+D to quit")
	fmt.Println()

	for cli.running {
		line, err := cli.readline.Readline()
		if err != nil {
			break
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if err := cli.ExecuteCommand(line); err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}

	return nil
}

func (cli *InteractiveCLI) ExecuteCommand(input string) error {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return nil
	}

	command := strings.ToLower(parts[0])
	args := parts[1:]

	switch command {
	case "help", "?":
		cli.printHelp()
	case "exit", "quit":
		cli.running = false
		fmt.Println("Goodbye!")
	case "scan":
		return cli.runScan(args)
	case "plugin", "plugins":
		return cli.handlePluginCommand(args)
	case "target", "targets":
		return cli.handleTargetCommand(args)
	case "list":
		return cli.handleListCommand(args)
	case "search":
		return cli.handleSearchCommand(args)
	case "set":
		return cli.handleSetCommand(args)
	case "show":
		return cli.handleShowCommand(args)
	case "clear":
		cli.clearScreen()
	default:
		fmt.Printf("Unknown command: %s. Type 'help' for available commands.\n", command)
	}

	return nil
}

func (cli *InteractiveCLI) printHelp() {
	fmt.Println("Available commands:")
	fmt.Println("  scan [target]              - Start scan for target(s)")
	fmt.Println("  plugin list                - List all available plugins")
	fmt.Println("  plugin enable <name>       - Enable a plugin")
	fmt.Println("  plugin disable <name>      - Disable a plugin")
	fmt.Println("  plugin search <query>      - Search plugins by name/description")
	fmt.Println("  plugin run <name>          - Run a single plugin")
	fmt.Println("  plugin run-all             - Run all enabled plugins")
	fmt.Println("  target list                - List current targets")
	fmt.Println("  target add <target>        - Add a target")
	fmt.Println("  target remove <target>     - Remove a target")
	fmt.Println("  list tests                - List available tests")
	fmt.Println("  search tests <query>      - Search tests by keyword")
	fmt.Println("  set <key> <value>          - Set configuration value")
	fmt.Println("  show <key>                 - Show configuration value")
	fmt.Println("  clear                      - Clear screen")
	fmt.Println("  help, ?                    - Show this help message")
	fmt.Println("  exit, quit                 - Exit interactive mode")
}

func (cli *InteractiveCLI) Stop() {
	cli.running = false
	cli.readline.Close()
}

func (cli *InteractiveCLI) clearScreen() {
	fmt.Print("\033[H\033[2J")
}
