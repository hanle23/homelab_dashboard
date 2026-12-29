package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Source is a read-only data provider for widgets. Implementations translate a
// connection plus per-widget params into a decoded JSON response.
type Source interface {
	Fetch(ctx context.Context, params map[string]any) (any, error)
}

func newSource(conn Connection) (Source, error) {
	switch strings.ToLower(strings.TrimSpace(conn.Type)) {
	case "", "http":
		return &httpSource{conn: conn}, nil
	case "prometheus":
		return &prometheusSource{conn: conn}, nil
	default:
		return nil, fmt.Errorf("unsupported connection type %q", conn.Type)
	}
}

func applyAuth(req *http.Request, auth AuthConfig) error {
	switch strings.ToLower(strings.TrimSpace(auth.Type)) {
	case "", "none":
		return nil
	case "bearer":
		if auth.Value == "" {
			return fmt.Errorf("auth type bearer requires value")
		}
		req.Header.Set("Authorization", "Bearer "+auth.Value)
	case "header":
		if auth.Header == "" {
			return fmt.Errorf("auth type header requires header")
		}
		if auth.Value == "" {
			return fmt.Errorf("auth type header requires value")
		}
		req.Header.Set(auth.Header, auth.Value)
	default:
		return fmt.Errorf("unsupported auth type %q", auth.Type)
	}
	return nil
}

func getJSON(ctx context.Context, conn Connection, endpoint string) (any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if err := applyAuth(req, conn.Auth); err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}

	var data any
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return data, nil
}
