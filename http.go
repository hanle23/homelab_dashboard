package main

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

type httpSource struct {
	conn Connection
}

func (s *httpSource) Fetch(ctx context.Context, params map[string]any) (any, error) {
	path, _ := params["path"].(string)
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("http source: config.path is required")
	}

	endpoint := strings.TrimRight(s.conn.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}

	if rawParams, ok := params["params"].(map[string]any); ok {
		q := u.Query()
		for key, raw := range rawParams {
			q.Set(key, fmt.Sprint(raw))
		}
		u.RawQuery = q.Encode()
	}

	return getJSON(ctx, s.conn, u.String())
}

type prometheusSource struct {
	conn Connection
}

func (s *prometheusSource) Fetch(ctx context.Context, params map[string]any) (any, error) {
	if query, ok := params["query"].(string); ok && strings.TrimSpace(query) != "" {
		if _, hasQueries := params["queries"]; hasQueries {
			return nil, fmt.Errorf("prometheus source: config.query and config.queries cannot both be set")
		}
		return s.query(ctx, query)
	}

	rawQueries, ok := params["queries"].(map[string]any)
	if !ok || len(rawQueries) == 0 {
		return nil, fmt.Errorf("prometheus source: config.query or config.queries is required")
	}

	results := make(map[string]any, len(rawQueries))
	for name, raw := range rawQueries {
		query := fmt.Sprint(raw)
		if strings.TrimSpace(query) == "" {
			return nil, fmt.Errorf("prometheus source: query %q is empty", name)
		}
		data, err := s.query(ctx, query)
		if err != nil {
			return nil, fmt.Errorf("query %q: %w", name, err)
		}
		results[name] = data
	}
	return results, nil
}

func (s *prometheusSource) query(ctx context.Context, query string) (any, error) {
	u, err := url.Parse(strings.TrimRight(s.conn.BaseURL, "/") + "/api/v1/query")
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}
	q := u.Query()
	q.Set("query", query)
	u.RawQuery = q.Encode()

	data, err := getJSON(ctx, s.conn, u.String())
	if err != nil {
		return nil, err
	}

	if payload, ok := data.(map[string]any); ok {
		if status, _ := payload["status"].(string); status == "error" {
			msg, _ := payload["error"].(string)
			return nil, fmt.Errorf("prometheus error: %s", msg)
		}
	}
	return data, nil
}
