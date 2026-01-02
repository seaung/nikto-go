package plugins

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/seaung/nikto-go/internal/core"
	"github.com/seaung/nikto-go/internal/plugin"
	"github.com/seaung/nikto-go/internal/types"
)

func init() {
	base := &plugin.PluginBase{
		Name:        "headers",
		FullName:    "HTTP Headers",
		Author:      "Seaung",
		Description: "Performs various checks against the headers returned from an HTTP request.",
		Copyright:   "2025",
	}

	p := plugin.RegisterPlugin(base)

	p.Hooks[plugin.HookScan] = plugin.NewHook(
		plugin.HookScan,
		headersScan,
		50,
	)
}

func headersScan(target *types.Target, params map[string]string, req *types.Request, resp *types.Response) error {
	httpClient := core.NewHTTPClient(core.ConfigFile.UserAgent, nil)

	request := &types.Request{
		Method: "GET",
		URI:    "/",
	}

	response, err := httpClient.Fetch(target, request)
	if err != nil {
		return fmt.Errorf("failed to fetch headers: %w", err)
	}

	skipHeaders := map[string]bool{
		"date":           true,
		"content-type":   true,
		"content-length": true,
		"connection":     true,
	}

	for header, value := range response.Headers {
		if skipHeaders[strings.ToLower(header)] {
			continue
		}

		checkHeader(target, header, value)
	}

	return nil
}

func checkHeader(target *types.Target, header string, value string) {
	headerLower := strings.ToLower(header)
	valueLower := strings.ToLower(value)

	switch headerLower {
	case "server":
		if valueLower != "" {
			fmt.Printf("  Server header: %s\n", value)
		}

	case "x-powered-by":
		if valueLower != "" {
			fmt.Printf("  X-Powered-By header: %s\n", value)
		}

	case "x-frame-options":
		if valueLower == "" {
			fmt.Printf("  [WARN] Missing X-Frame-Options header\n")
		}

	case "x-xss-protection":
		if valueLower == "" {
			fmt.Printf("  [WARN] Missing X-XSS-Protection header\n")
		}

	case "strict-transport-security":
		if valueLower == "" && target.SSL {
			fmt.Printf("  [WARN] Missing Strict-Transport-Security header on HTTPS\n")
		}

	case "content-security-policy":
		if valueLower == "" {
			fmt.Printf("  [WARN] Missing Content-Security-Policy header\n")
		}
	}

	if containsIPAddress(value) {
		fmt.Printf("  [INFO] IP address found in %s header: %s\n", header, value)
	}

	if containsInternalIP(value) {
		fmt.Printf("  [WARN] Internal IP address found in %s header: %s\n", header, value)
	}
}

func containsIPAddress(s string) bool {
	ipPattern := `\b(?:\d{1,3}\.){3}\d{1,3}\b`
	matched, _ := regexp.MatchString(ipPattern, s)
	return matched
}

func containsInternalIP(s string) bool {
	internalPatterns := []string{
		`\b10\.\d{1,3}\.\d{1,3}\.\d{1,3}\b`,
		`\b172\.(1[6-9]|2[0-9]|3[0-1])\.\d{1,3}\.\d{1,3}\b`,
		`\b192\.168\.\d{1,3}\.\d{1,3}\b`,
	}

	for _, pattern := range internalPatterns {
		matched, _ := regexp.MatchString(pattern, s)
		if matched {
			return true
		}
	}

	return false
}
