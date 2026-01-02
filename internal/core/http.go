package core

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/seaung/nikto-go/internal/types"
)

type HTTPClient struct {
	client    *http.Client
	userAgent string
	cookies   map[string]string
}

func NewHTTPClient(userAgent string, cookies map[string]string) types.HTTPClient {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     30 * time.Second,
	}

	return &HTTPClient{
		client: &http.Client{
			Transport: transport,
			Timeout:   30 * time.Second,
		},
		userAgent: userAgent,
		cookies:   cookies,
	}
}

func (c *HTTPClient) Fetch(target *types.Target, req *types.Request) (*types.Response, error) {
	fullURL := target.GetURL()
	if !strings.HasPrefix(req.URI, "/") {
		if strings.Contains(req.URI, "://") {
			fullURL = req.URI
		} else {
			fullURL = fullURL + req.URI
		}
	} else {
		if !strings.HasSuffix(fullURL, "/") && strings.HasPrefix(req.URI, "/") {
			fullURL = fullURL + req.URI
		} else if strings.HasSuffix(fullURL, "/") && !strings.HasPrefix(req.URI, "/") {
			fullURL = fullURL + req.URI
		} else {
			fullURL = fullURL + req.URI
		}
	}

	httpReq, err := http.NewRequest(req.Method, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("User-Agent", c.userAgent)

	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}

	for key, value := range c.cookies {
		httpReq.Header.Add("Cookie", fmt.Sprintf("%s=%s", key, value))
	}

	if target.VHost != "" {
		httpReq.Host = target.VHost
	}

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to perform request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	response := &types.Response{
		StatusCode: resp.StatusCode,
		Headers:    make(map[string]string),
		Body:       string(body),
		Request:    req,
	}

	for key, values := range resp.Header {
		if len(values) > 0 {
			response.Headers[key] = values[0]
		}
	}

	if target.Banner == "" {
		if server, ok := response.Headers["Server"]; ok {
			target.Banner = server
		}
	}

	return response, nil
}

func (c *HTTPClient) CheckPort(target *types.Target) error {
	req := &types.Request{
		Method: "GET",
		URI:    "/",
	}

	_, err := c.Fetch(target, req)
	return err
}

func Is404(uri string, content string, statusCode int, location string) bool {
	if statusCode >= 400 && statusCode < 500 {
		return true
	}

	if statusCode == 302 || statusCode == 301 {
		if location != "" {
			loc, err := url.Parse(location)
			if err == nil {
				baseHost := fmt.Sprintf("%s://%s", loc.Scheme, loc.Host)
				if strings.Contains(baseHost, "error") || strings.Contains(baseHost, "notfound") {
					return true
				}
			}
		}
	}

	if content == "" {
		return true
	}

	errorStrings := []string{
		"not found",
		"error 404",
		"object not found",
		"cannot find",
		"page cannot be found",
	}

	contentLower := strings.ToLower(content)
	for _, errStr := range errorStrings {
		if strings.Contains(contentLower, errStr) {
			return true
		}
	}

	return false
}
