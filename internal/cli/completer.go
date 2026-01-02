package cli

type Completer struct {
	commands []string
}

func NewCompleter() *Completer {
	return &Completer{
		commands: []string{
			"help", "?",
			"exit", "quit",
			"scan",
			"plugin", "plugins",
			"target", "targets",
			"list",
			"search",
			"set",
			"show",
			"clear",
		},
	}
}

func (c *Completer) Do(line []rune, pos int) ([][]rune, int) {
	text := string(line)
	words := splitWords(text)

	if len(words) == 0 {
		return nil, 0
	}

	var suggestions []string

	switch words[0] {
	case "plugin", "plugins":
		suggestions = c.completePluginCommand(words)
	case "target", "targets":
		suggestions = c.completeTargetCommand(words)
	case "list":
		suggestions = []string{"tests", "plugins", "targets"}
	case "search":
		suggestions = []string{"tests", "plugins"}
	case "set", "show":
		suggestions = []string{"useragent", "maxfailures", "verbose", "debug"}
	default:
		if len(words) == 1 {
			suggestions = c.commands
		}
	}

	if len(suggestions) == 0 {
		return nil, 0
	}

	filtered := filterSuggestions(suggestions, text)
	result := make([][]rune, len(filtered))
	for i, s := range filtered {
		result[i] = []rune(s)
	}

	return result, len(line)
}

func (c *Completer) completePluginCommand(words []string) []string {
	if len(words) == 1 {
		return []string{"list", "enable", "disable", "search", "run", "run-all"}
	}

	if len(words) == 2 {
		switch words[1] {
		case "enable", "disable", "run":
			return []string{"headers", "paths", "tests", "ssl", "robots", "cookies"}
		}
	}

	return nil
}

func (c *Completer) completeTargetCommand(words []string) []string {
	if len(words) == 1 {
		return []string{"list", "add", "remove"}
	}

	return nil
}

func splitWords(text string) []string {
	var words []string
	var current string
	inQuote := false

	for _, r := range text {
		if r == '"' {
			inQuote = !inQuote
		} else if r == ' ' && !inQuote {
			if current != "" {
				words = append(words, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}

	if current != "" {
		words = append(words, current)
	}

	return words
}

func filterSuggestions(suggestions []string, text string) []string {
	var filtered []string
	lastWord := getLastWord(text)

	for _, s := range suggestions {
		if startsWith(s, lastWord) {
			filtered = append(filtered, s)
		}
	}

	return filtered
}

func getLastWord(text string) string {
	words := splitWords(text)
	if len(words) == 0 {
		return ""
	}
	return words[len(words)-1]
}

func startsWith(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return s[:len(prefix)] == prefix
}
