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
		Name:        "robots",
		FullName:    "Robots.txt Checker",
		Author:      "Seaung",
		Description: "Checks for robots.txt file and analyzes its contents.",
		Copyright:   "2025",
	}

	p := plugin.RegisterPlugin(base)

	p.Hooks[plugin.HookScan] = plugin.NewHook(
		plugin.HookScan,
		robotsScan,
		50,
	)
}

func robotsScan(target *types.Target, params map[string]string, req *types.Request, resp *types.Response) error {
	httpClient := core.NewHTTPClient(core.ConfigFile.UserAgent, nil)

	request := &types.Request{
		Method: "GET",
		URI:    "/robots.txt",
	}

	response, err := httpClient.Fetch(target, request)
	if err != nil {
		return nil
	}

	if response.StatusCode == 200 {
		fmt.Printf("  [INFO] robots.txt found\n")

		if len(response.Body) > 0 {
			fmt.Printf("  [INFO] robots.txt content:\n")
			lines := strings.Split(response.Body, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line != "" && !strings.HasPrefix(line, "#") {
					fmt.Printf("    %s\n", line)
				}
			}
		}
	}

	return nil
}
