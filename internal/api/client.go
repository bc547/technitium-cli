package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	base  *url.URL
	token string
	http  *http.Client
}

type Error struct {
	StatusCode   int
	Message      string
	InnerMessage string
}

func (e *Error) Error() string {
	if e.InnerMessage != "" {
		return fmt.Sprintf("Technitium API: %s: %s", e.Message, e.InnerMessage)
	}
	return "Technitium API: " + e.Message
}

type Options struct {
	Server, Token string
	Timeout       time.Duration
	Insecure      bool
}

func New(opts Options) (*Client, error) {
	if opts.Server == "" {
		return nil, fmt.Errorf("server URL is required")
	}
	u, err := url.Parse(opts.Server)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("invalid server URL %q", opts.Server)
	}
	if opts.Token == "" {
		return nil, fmt.Errorf("API token is required")
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 30 * time.Second
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: opts.Insecure} //nolint:gosec // explicit --insecure opt-in
	return &Client{base: u, token: opts.Token, http: &http.Client{Timeout: opts.Timeout, Transport: tr}}, nil
}

func (c *Client) Do(ctx context.Context, method, endpoint string, params url.Values) (json.RawMessage, error) {
	endpoint = strings.TrimPrefix(endpoint, "/")
	if !strings.HasPrefix(endpoint, "api/") {
		endpoint = "api/" + endpoint
	}
	u := c.base.ResolveReference(&url.URL{Path: strings.TrimSuffix(c.base.Path, "/") + "/" + endpoint})
	var body io.Reader
	if method == http.MethodGet {
		u.RawQuery = params.Encode()
	} else {
		body = strings.NewReader(params.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", endpoint, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	var envelope struct{ Status, ErrorMessage, InnerErrorMessage string }
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, fmt.Errorf("decode response (HTTP %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || envelope.Status != "ok" {
		message := envelope.ErrorMessage
		if message == "" {
			message = resp.Status
		}
		if message == "" {
			message = http.StatusText(resp.StatusCode)
		}
		return nil, &Error{StatusCode: resp.StatusCode, Message: message, InnerMessage: envelope.InnerErrorMessage}
	}
	return bytes.Clone(data), nil
}
