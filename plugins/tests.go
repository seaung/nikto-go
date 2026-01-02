package plugins

import (
	"fmt"

	"github.com/seaung/nikto-go/internal/core"
	"github.com/seaung/nikto-go/internal/database"
	"github.com/seaung/nikto-go/internal/plugin"
	"github.com/seaung/nikto-go/internal/types"
)

var (
	allTests []*database.Test
)

func init() {
	base := &plugin.PluginBase{
		Name:        "tests",
		FullName:    "Test Runner",
		Author:      "Seaung",
		Description: "Runs the full test suite from db_tests database.",
		Copyright:   "2025",
	}

	p := plugin.RegisterPlugin(base)

	p.Hooks[plugin.HookStart] = plugin.NewHook(
		plugin.HookStart,
		testsLoad,
		50,
	)

	p.Hooks[plugin.HookScan] = plugin.NewHook(
		plugin.HookScan,
		testsScan,
		50,
	)
}

func testsLoad(target *types.Target, params map[string]string, req *types.Request, resp *types.Response) error {
	tests, err := database.LoadTests(core.ConfigFile.DatabaseDir)
	if err != nil {
		return fmt.Errorf("failed to load tests: %w", err)
	}

	allTests = tests
	return nil
}

func testsScan(target *types.Target, params map[string]string, req *types.Request, resp *types.Response) error {
	if len(allTests) == 0 {
		return nil
	}

	httpClient := core.NewHTTPClient(core.ConfigFile.UserAgent, nil)

	fmt.Printf("  Running %d tests...\n", len(allTests))

	for _, test := range allTests {
		request := &types.Request{
			Method: test.Method,
			URI:    test.URI,
		}

		response, err := httpClient.Fetch(target, request)
		if err != nil {
			continue
		}

		if shouldReport(test, response) {
			if test.Summary != "" {
				fmt.Printf("  [FOUND] %s\n", test.Summary)
			} else {
				fmt.Printf("  [FOUND] %s returned %d\n", test.URI, response.StatusCode)
			}

			if test.References != "" {
				fmt.Printf("    Reference: %s\n", test.References)
			}
		}
	}

	return nil
}

func shouldReport(test *database.Test, response *types.Response) bool {
	if core.Is404(test.URI, response.Body, response.StatusCode, response.Headers["Location"]) {
		return false
	}

	if test.Match1 != "" {
		return matchesPattern(test.Match1, response.Body, response.Headers, response.StatusCode)
	}

	if test.Fail1 != "" {
		return !matchesPattern(test.Fail1, response.Body, response.Headers, response.StatusCode)
	}

	return true
}

func matchesPattern(pattern string, body string, headers map[string]string, statusCode int) bool {
	if pattern == "" {
		return false
	}

	if statusCode == 200 && pattern == "200" {
		return true
	}

	if contains(body, pattern) {
		return true
	}

	for _, value := range headers {
		if contains(value, pattern) {
			return true
		}
	}

	return false
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
