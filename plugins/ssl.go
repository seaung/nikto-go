package plugins

import (
	"fmt"

	"github.com/seaung/nikto-go/internal/core"
	"github.com/seaung/nikto-go/internal/plugin"
	"github.com/seaung/nikto-go/internal/types"
)

func init() {
	base := &plugin.PluginBase{
		Name:        "ssl",
		FullName:    "SSL/TLS Checker",
		Author:      "Seaung",
		Description: "Checks SSL/TLS configuration and certificate information.",
		Copyright:   "2025",
	}

	p := plugin.RegisterPlugin(base)

	p.Hooks[plugin.HookScan] = plugin.NewHook(
		plugin.HookScan,
		sslScan,
		50,
	)
}

func sslScan(target *types.Target, params map[string]string, req *types.Request, resp *types.Response) error {
	if !target.SSL {
		return nil
	}

	httpClient := core.NewHTTPClient(core.ConfigFile.UserAgent, nil)

	request := &types.Request{
		Method: "GET",
		URI:    "/",
	}

	response, err := httpClient.Fetch(target, request)
	if err != nil {
		return fmt.Errorf("failed to fetch SSL info: %w", err)
	}

	if serverHeader, ok := response.Headers["Server"]; ok {
		fmt.Printf("  [INFO] Server header: %s\n", serverHeader)
	}

	if strictTransport, ok := response.Headers["Strict-Transport-Security"]; ok {
		fmt.Printf("  [INFO] HSTS: %s\n", strictTransport)
	} else {
		fmt.Printf("  [WARN] Missing HSTS header\n")
	}

	return nil
}
