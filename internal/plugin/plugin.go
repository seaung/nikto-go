package plugin

import (
	"github.com/seaung/nikto-go/internal/types"
)

type PluginBase struct {
	Name        string
	FullName    string
	Author      string
	Description string
	Copyright   string
	Version     string
}

func (p *PluginBase) ToPlugin() *Plugin {
	return &Plugin{
		Name:        p.Name,
		FullName:    p.FullName,
		Author:      p.Author,
		Description: p.Description,
		Copyright:   p.Copyright,
		Version:     p.Version,
		Hooks:       make(map[HookType]*Hook),
		Parameters:  make(map[string]string),
		Enabled:     false,
	}
}

func RegisterPlugin(base *PluginBase) *Plugin {
	registry := GetRegistry()
	p := base.ToPlugin()
	registry.Register(p)
	return p
}

func NewHook(hookType HookType, method func(target *types.Target, params map[string]string, req *types.Request, resp *types.Response) error, weight int) *Hook {
	return &Hook{
		Type:   hookType,
		Method: method,
		Weight: weight,
	}
}
