package core

import (
	"fmt"
	"sync"
	"time"

	"github.com/seaung/nikto-go/internal/database"
	"github.com/seaung/nikto-go/internal/plugin"
	"github.com/seaung/nikto-go/internal/types"
)

func RunHooks(target *types.Target, hookType plugin.HookType, req *types.Request, resp *types.Response) error {
	registry := plugin.GetRegistry()
	plugins := registry.GetAll()

	var hooks []struct {
		plugin *plugin.Plugin
		hook   *plugin.Hook
	}

	for _, p := range plugins {
		if !p.Enabled {
			continue
		}

		if hook, ok := p.Hooks[hookType]; ok {
			hooks = append(hooks, struct {
				plugin *plugin.Plugin
				hook   *plugin.Hook
			}{p, hook})
		}
	}

	for _, h := range hooks {
		if h.hook.Method != nil {
			if err := h.hook.Method(target, h.plugin.Parameters, req, resp); err != nil {
				fmt.Printf("Error running hook %s for plugin %s: %v\n", hookType, h.plugin.Name, err)
			}
		}
	}

	return nil
}

func StartHooks(target *types.Target) error {
	return RunHooks(target, plugin.HookStart, nil, nil)
}

func ScanHooks(target *types.Target, req *types.Request, resp *types.Response) error {
	return RunHooks(target, plugin.HookScan, req, resp)
}

func PrefetchHooks(target *types.Target, req *types.Request) error {
	return RunHooks(target, plugin.HookPrefetch, req, nil)
}

func PostfetchHooks(target *types.Target, req *types.Request, resp *types.Response) error {
	return RunHooks(target, plugin.HookPostfetch, req, resp)
}

func ReportHooks(target *types.Target) error {
	return RunHooks(target, plugin.HookReport, nil, nil)
}

type Scanner struct {
	Targets     []*types.Target
	Plugins     []*plugin.Plugin
	HTTPClient  types.HTTPClient
	Results     []*types.Result
	MaxFailures int
	Verbose     bool
	Debug       bool
	SaveResults string
}

func NewScanner(targets []*types.Target, plugins []*plugin.Plugin, httpClient types.HTTPClient) *Scanner {
	return &Scanner{
		Targets:    targets,
		Plugins:    plugins,
		HTTPClient: httpClient,
		Results:    make([]*types.Result, 0),
	}
}

func (s *Scanner) Scan() error {
	var wg sync.WaitGroup
	resultsChan := make(chan *types.Result, 100)

	for _, target := range s.Targets {
		wg.Add(1)
		go func(t *types.Target) {
			defer wg.Done()
			s.scanTarget(t, resultsChan)
		}(target)
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	for result := range resultsChan {
		s.Results = append(s.Results, result)
	}

	return nil
}

func (s *Scanner) scanTarget(target *types.Target, resultsChan chan<- *types.Result) {
	if !target.Test {
		resultsChan <- &types.Result{
			Message:   target.ErrorMessage,
			Target:    target,
			Timestamp: time.Now(),
		}
		return
	}

	target.StartTime = time.Now().Unix()

	fmt.Printf("\n%s\n", AppVars.Div)
	fmt.Printf("Starting scan for %s\n", target.GetDisplayName())
	fmt.Printf("Server: %s\n", target.Banner)
	fmt.Printf("%s\n", AppVars.Div)

	StartHooks(target)
	ScanHooks(target, nil, nil)

	target.EndTime = time.Now().Unix()
}

func (s *Scanner) AddVulnerability(target *types.Target, message string, osvdb string, refs string, method string, uri string, req *types.Request, resp *types.Response) {
	result := &types.Result{
		Message:    message,
		OSVDB:      osvdb,
		References: refs,
		Method:     method,
		URI:        uri,
		Request:    req,
		Response:   resp,
		Target:     target,
		Timestamp:  time.Now(),
	}

	target.TotalVulns++
	s.Results = append(s.Results, result)

	fmt.Printf("+ %s\n", message)
	if refs != "" {
		fmt.Printf("  See: %s\n", refs)
	}
}

func (s *Scanner) PrintResults() {
	fmt.Printf("\n%s\n", AppVars.Div)
	fmt.Printf("Scan Summary\n")
	fmt.Printf("%s\n", AppVars.Div)

	for _, target := range s.Targets {
		duration := target.EndTime - target.StartTime
		fmt.Printf("\nTarget: %s\n", target.GetDisplayName())
		fmt.Printf("  Total vulnerabilities: %d\n", target.TotalVulns)
		fmt.Printf("  Total errors: %d\n", target.TotalErrors)
		fmt.Printf("  Duration: %d seconds\n", duration)
	}

	fmt.Printf("\nTotal results: %d\n", len(s.Results))
}

func (s *Scanner) LoadTests() ([]*database.Test, error) {
	tests, err := database.LoadTests(ConfigFile.DatabaseDir)
	if err != nil {
		return nil, err
	}
	return tests, nil
}
