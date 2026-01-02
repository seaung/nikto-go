package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrPluginNotFound = fmt.Errorf("plugin not found")
	ErrPluginLoad     = fmt.Errorf("plugin load error")
)

type Loader struct {
	pluginDir string
}

func NewLoader(pluginDir string) *Loader {
	return &Loader{
		pluginDir: pluginDir,
	}
}

func (l *Loader) LoadAll() error {
	registry := GetRegistry()

	if len(registry.GetAll()) > 0 {
		return nil
	}

	files, err := os.ReadDir(l.pluginDir)
	if err != nil {
		return fmt.Errorf("failed to read plugin directory: %w", err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		name := file.Name()
		if !strings.HasSuffix(name, ".plugin") && !strings.HasSuffix(name, ".go") {
			continue
		}

		pluginName := strings.TrimSuffix(name, filepath.Ext(name))
		pluginName = strings.TrimPrefix(pluginName, "nikto_")

		p := &Plugin{
			Name:      pluginName,
			Enabled:   false,
			Hooks:     make(map[HookType]*Hook),
			Parameters: make(map[string]string),
		}

		registry.Register(p)
	}

	return nil
}

func (l *Loader) LoadByName(name string) (*Plugin, error) {
	registry := GetRegistry()
	p, ok := registry.Get(name)
	if !ok {
		return nil, ErrPluginNotFound
	}
	return p, nil
}

func (l *Loader) ExpandPluginList(pluginList string) ([]string, error) {
	var result []string

	macros := map[string]string{
		"@@ALL":     "all",
		"@@DEFAULT": "default",
		"@@NONE":    "",
	}

	items := strings.Split(pluginList, ";")
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}

		if strings.HasPrefix(item, "@@") {
			if expanded, ok := macros[item]; ok {
				if expanded != "" {
					result = append(result, expanded)
				}
			}
		} else if strings.HasPrefix(item, "-@@") {
			macroName := strings.TrimPrefix(item, "-")
			if _, ok := macros[macroName]; ok {
				continue
			}
		} else {
			result = append(result, item)
		}
	}

	return result, nil
}

func (l *Loader) ListPlugins() []*Plugin {
	registry := GetRegistry()
	return registry.GetAll()
}

func (l *Loader) EnablePlugins(pluginList string) error {
	expanded, err := l.ExpandPluginList(pluginList)
	if err != nil {
		return err
	}

	registry := GetRegistry()
	registry.DisableAll()

	if len(expanded) == 0 || expanded[0] == "none" {
		return nil
	}

	for _, name := range expanded {
		if name == "all" {
			registry.EnableAll()
			continue
		}

		if err := registry.Enable(name); err != nil {
			return err
		}
	}

	return nil
}

func lower(s string) string {
	return strings.ToLower(s)
}

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
