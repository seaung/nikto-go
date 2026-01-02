package plugins

import (
	"fmt"
	"strings"

	"github.com/seaung/nikto-go/internal/core"
	"github.com/seaung/nikto-go/internal/plugin"
	"github.com/seaung/nikto-go/internal/types"
)

func init() {
	base := &plugin.PluginBase{
		Name:        "cookies",
		FullName:    "Cookie Analyzer",
		Author:      "Seaung",
		Description: "Analyzes cookies set by the server for security issues.",
		Copyright:   "2025",
	}

	p := plugin.RegisterPlugin(base)

	p.Hooks[plugin.HookScan] = plugin.NewHook(
		plugin.HookScan,
		cookiesScan,
		50,
	)
}

func cookiesScan(target *types.Target, params map[string]string, req *types.Request, resp *types.Response) error {
	httpClient := core.NewHTTPClient(core.ConfigFile.UserAgent, nil)

	request := &types.Request{
		Method: "GET",
		URI:    "/",
	}

	response, err := httpClient.Fetch(target, request)
	if err != nil {
		return nil
	}

	if setCookie, ok := response.Headers["Set-Cookie"]; ok {
		fmt.Printf("  [INFO] Cookies set:\n")
		analyzeCookies(setCookie)
	}

	return nil
}

func analyzeCookies(setCookieHeader string) {
	cookies := strings.Split(setCookieHeader, ";")

	for _, cookie := range cookies {
		cookie = strings.TrimSpace(cookie)

		if strings.Contains(cookie, "=") {
			parts := strings.SplitN(cookie, "=", 2)
			name := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			if name == "" {
				continue
			}

			fmt.Printf("    %s = %s\n", name, value)

			if strings.ToLower(name) == "sessionid" || strings.ToLower(name) == "jsessionid" {
				fmt.Printf("      [INFO] Session cookie detected\n")
			}

			if strings.Contains(cookie, "Secure") {
				fmt.Printf("      [OK] Secure flag set\n")
			} else {
				fmt.Printf("      [WARN] Missing Secure flag\n")
			}

			if strings.Contains(cookie, "HttpOnly") {
				fmt.Printf("      [OK] HttpOnly flag set\n")
			} else {
				fmt.Printf("      [WARN] Missing HttpOnly flag\n")
			}

			if strings.Contains(cookie, "SameSite") {
				fmt.Printf("      [OK] SameSite attribute set\n")
			} else {
				fmt.Printf("      [WARN] Missing SameSite attribute\n")
			}
		}
	}
}
