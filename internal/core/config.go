package core

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	UserAgent      string
	CheckMethods   []string
	SkipPorts      []string
	MaxFailures    int
	PluginDir      string
	DatabaseDir    string
	TemplateDir    string
	StaticCookies  string
	ProxyHost      string
	ProxyPort      string
	ProxyUser      string
	ProxyPass      string
	DefaultPlugins string
}

type Variables struct {
	Name     string
	Version  string
	Div      string
	DeferOut bool
}

var (
	ConfigFile Config
	AppVars    = Variables{
		Name:    "Nikto",
		Version: "2.5.0",
		Div:     strings.Repeat("-", 75),
	}
)

func LoadConfig(configPath string) error {
	if configPath == "" {
		configPath = "nikto.conf"
	}

	file, err := os.Open(configPath)
	if err != nil {
		return fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "USERAGENT":
			ConfigFile.UserAgent = value
		case "CHECKMETHODS":
			ConfigFile.CheckMethods = strings.Split(value, " ")
		case "SKIPPORTS":
			ConfigFile.SkipPorts = strings.Split(value, " ")
		case "FAILURES":
			if value != "" {
				fmt.Sscanf(value, "%d", &ConfigFile.MaxFailures)
			}
		case "PLUGINDIR":
			ConfigFile.PluginDir = value
		case "DBDIR":
			ConfigFile.DatabaseDir = value
		case "TEMPLATEDIR":
			ConfigFile.TemplateDir = value
		case "STATIC-COOKIE":
			ConfigFile.StaticCookies = value
		case "PROXYHOST":
			ConfigFile.ProxyHost = value
		case "PROXYPORT":
			ConfigFile.ProxyPort = value
		case "PROXYUSER":
			ConfigFile.ProxyUser = value
		case "PROXYPASS":
			ConfigFile.ProxyPass = value
		case "@@DEFAULT":
			ConfigFile.DefaultPlugins = value
		}
	}

	if ConfigFile.PluginDir == "" {
		ConfigFile.PluginDir = "../program/plugins"
	}
	if ConfigFile.DatabaseDir == "" {
		ConfigFile.DatabaseDir = "../program/databases"
	}
	if ConfigFile.TemplateDir == "" {
		ConfigFile.TemplateDir = "../program/templates"
	}

	return scanner.Err()
}

func SetupDirs() error {
	if !filepath.IsAbs(ConfigFile.PluginDir) {
		absPath, err := filepath.Abs(ConfigFile.PluginDir)
		if err != nil {
			return err
		}
		ConfigFile.PluginDir = absPath
	}

	if !filepath.IsAbs(ConfigFile.DatabaseDir) {
		absPath, err := filepath.Abs(ConfigFile.DatabaseDir)
		if err != nil {
			return err
		}
		ConfigFile.DatabaseDir = absPath
	}

	if !filepath.IsAbs(ConfigFile.TemplateDir) {
		absPath, err := filepath.Abs(ConfigFile.TemplateDir)
		if err != nil {
			return err
		}
		ConfigFile.TemplateDir = absPath
	}

	return nil
}
