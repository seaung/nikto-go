package types

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Target struct {
	Hostname    string
	IP          string
	Port        int
	SSL         bool
	Root        string
	VHost       string
	Display     string
	Test        bool
	TotalVulns  int
	TotalErrors int
	StartTime   int64
	EndTime     int64
	Banner      string
	ErrorMessage string
	CookieJar   map[string]string
}

type Request struct {
	Method  string
	URI     string
	Headers map[string]string
	Body    string
}

type Response struct {
	StatusCode int
	Headers    map[string]string
	Body       string
	Content    string
	Request    *Request
}

type Result struct {
	ID          string
	Message     string
	OSVDB       string
	References  string
	Method      string
	URI         string
	Request     *Request
	Response    *Response
	Target      *Target
	Severity    int
	Timestamp   time.Time
}

type HTTPClient interface {
	Fetch(target *Target, req *Request) (*Response, error)
	CheckPort(target *Target) error
}

func (t *Target) GetURL() string {
	protocol := "http"
	if t.SSL {
		protocol = "https"
	}

	root := t.Root
	if root == "" {
		root = "/"
	}

	return fmt.Sprintf("%s://%s:%d%s", protocol, t.Hostname, t.Port, root)
}

func (t *Target) GetDisplayName() string {
	if t.Display != "" {
		return t.Display
	}
	return fmt.Sprintf("%s:%d", t.Hostname, t.Port)
}

func ParseTargets(targetStr string, ports string, ssl bool, root string) ([]*Target, error) {
	var targets []*Target

	targetParts := strings.Split(targetStr, ",")
	for _, target := range targetParts {
		target = strings.TrimSpace(target)
		if target == "" {
			continue
		}

		host, portStr, err := parseHostPort(target)
		if err != nil {
			return nil, fmt.Errorf("invalid target %s: %w", target, err)
		}

		if portStr == "" {
			portStr = ports
		}

		portList := strings.Split(portStr, ",")
		for _, p := range portList {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}

			port, err := strconv.Atoi(p)
			if err != nil {
				return nil, fmt.Errorf("invalid port %s: %w", p, err)
			}

			if port <= 0 || port > 65535 {
				return nil, fmt.Errorf("port %d out of range", port)
			}

			t := &Target{
				Hostname:  host,
				Port:      port,
				SSL:       ssl,
				Root:      root,
				Display:   fmt.Sprintf("%s:%d", host, port),
				Test:      true,
				CookieJar: make(map[string]string),
			}

			if err := t.Resolve(); err != nil {
				t.Test = false
				t.ErrorMessage = err.Error()
			}

			targets = append(targets, t)
		}
	}

	return targets, nil
}

func parseHostPort(target string) (host string, port string, err error) {
	if strings.Contains(target, "://") {
		u, err := url.Parse(target)
		if err != nil {
			return "", "", err
		}
		host = u.Hostname()
		port = u.Port()
		return host, port, nil
	}

	if strings.Contains(target, ":") {
		parts := strings.Split(target, ":")
		if len(parts) == 2 {
			host = parts[0]
			port = parts[1]
			return host, port, nil
		}
	}

	return target, "", nil
}

func (t *Target) Resolve() error {
	ips, err := net.LookupIP(t.Hostname)
	if err != nil {
		return fmt.Errorf("failed to resolve %s: %w", t.Hostname, err)
	}

	if len(ips) == 0 {
		return fmt.Errorf("no IP addresses found for %s", t.Hostname)
	}

	for _, ip := range ips {
		if ipv4 := ip.To4(); ipv4 != nil {
			t.IP = ipv4.String()
			return nil
		}
	}

	t.IP = ips[0].String()
	return nil
}
