package plugins

import (
	"fmt"
	"strings"

	"github.com/seaung/nikto-go/internal/core"
	"github.com/seaung/nikto-go/internal/database"
	"github.com/seaung/nikto-go/internal/plugin"
	"github.com/seaung/nikto-go/internal/types"
)

var (
	pathTests []*database.Test
)

func init() {
	base := &plugin.PluginBase{
		Name:        "paths",
		FullName:    "Path Discovery",
		Author:      "Seaung",
		Description: "Checks for common paths and files that may expose sensitive information.",
		Copyright:   "2025",
	}

	p := plugin.RegisterPlugin(base)

	p.Hooks[plugin.HookStart] = plugin.NewHook(
		plugin.HookStart,
		pathsLoad,
		50,
	)

	p.Hooks[plugin.HookScan] = plugin.NewHook(
		plugin.HookScan,
		pathsScan,
		50,
	)
}

func pathsLoad(target *types.Target, params map[string]string, req *types.Request, resp *types.Response) error {
	tests, err := database.LoadTests(core.ConfigFile.DatabaseDir)
	if err != nil {
		return fmt.Errorf("failed to load path tests: %w", err)
	}

	pathTests = filterPathTests(tests)
	return nil
}

func pathsScan(target *types.Target, params map[string]string, req *types.Request, resp *types.Response) error {
	if len(pathTests) == 0 {
		return nil
	}

	httpClient := core.NewHTTPClient(core.ConfigFile.UserAgent, nil)

	for _, test := range pathTests {
		request := &types.Request{
			Method: test.Method,
			URI:    test.URI,
		}

		response, err := httpClient.Fetch(target, request)
		if err != nil {
			continue
		}

		if !core.Is404(test.URI, response.Body, response.StatusCode, response.Headers["Location"]) {
			if test.Summary != "" {
				fmt.Printf("  [FOUND] %s\n", test.Summary)
			} else {
				fmt.Printf("  [FOUND] %s returned %d\n", test.URI, response.StatusCode)
			}
		}
	}

	return nil
}

func filterPathTests(tests []*database.Test) []*database.Test {
	var filtered []*database.Test

	for _, test := range tests {
		if strings.Contains(test.Tuning, "1") ||
			strings.Contains(test.Tuning, "2") ||
			strings.Contains(test.Tuning, "3") {
			filtered = append(filtered, test)
		}
	}

	return filtered
}
