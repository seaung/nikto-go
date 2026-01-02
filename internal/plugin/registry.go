package plugin

import (
	"sync"

	"github.com/seaung/nikto-go/internal/types"
)

type HookType string

const (
	HookScan      HookType = "scan"
	HookStart     HookType = "start"
	HookPrefetch  HookType = "prefetch"
	HookPostfetch HookType = "postfetch"
	HookReport    HookType = "report"
)

type Hook struct {
	Type      HookType
	Method    func(target *types.Target, params map[string]string, req *types.Request, resp *types.Response) error
	Weight    int
	Condition string
}

type Plugin struct {
	Name        string
	FullName    string
	Author      string
	Description string
	Copyright   string
	Version     string
	Hooks       map[HookType]*Hook
	Enabled     bool
	Parameters  map[string]string
	Weight      int
}

type Registry struct {
	plugins map[string]*Plugin
	mu      sync.RWMutex
}

var globalRegistry = &Registry{
	plugins: make(map[string]*Plugin),
}

func (r *Registry) Register(p *Plugin) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.plugins[p.Name] = p
}

func (r *Registry) Get(name string) (*Plugin, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.plugins[name]
	return p, ok
}

func (r *Registry) GetAll() []*Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()
	plugins := make([]*Plugin, 0, len(r.plugins))
	for _, p := range r.plugins {
		plugins = append(plugins, p)
	}
	return plugins
}

func (r *Registry) Search(query string) []*Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	query = lower(query)
	var results []*Plugin

	for _, p := range r.plugins {
		if lower(p.Name) == query ||
			lower(p.FullName) == query ||
			contains(lower(p.Description), query) ||
			contains(lower(p.Author), query) {
			results = append(results, p)
		}
	}

	return results
}

func (r *Registry) Enable(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.plugins[name]
	if !ok {
		return ErrPluginNotFound
	}

	p.Enabled = true
	return nil
}

func (r *Registry) Disable(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.plugins[name]
	if !ok {
		return ErrPluginNotFound
	}

	p.Enabled = false
	return nil
}

func (r *Registry) EnableAll() {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, p := range r.plugins {
		p.Enabled = true
	}
}

func (r *Registry) DisableAll() {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, p := range r.plugins {
		p.Enabled = false
	}
}

func (p *Plugin) Execute(target *types.Target, httpClient types.HTTPClient, resultsChan chan<- *types.Result) error {
	for _, hook := range p.Hooks {
		if hook.Method != nil {
			if err := hook.Method(target, p.Parameters, nil, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

func GetRegistry() *Registry {
	return globalRegistry
}
