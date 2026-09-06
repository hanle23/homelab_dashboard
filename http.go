package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type httpWidget struct {
	id           string
	title        string
	cols         int
	rows         int
	templatePath string
	conn         Connection
	config       map[string]any
}

func (h httpWidget) Name() string { return h.id }

func (h httpWidget) Fetch(ctx context.Context) (WidgetOutput, error) {
	path, _ := h.config["path"].(string)
	url := h.conn.BaseURL + path

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return WidgetOutput{}, fmt.Errorf("widget %s: %w", h.id, err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return WidgetOutput{}, fmt.Errorf("widget %s: %w", h.id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return WidgetOutput{}, fmt.Errorf("widget %s: status %d", h.id, resp.StatusCode)
	}

	var data any
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return WidgetOutput{}, fmt.Errorf("widget %s: decode %w", h.id, err)
	}

	return WidgetOutput{
		ID:           h.id,
		Title:        h.title,
		Cols:         h.cols,
		Rows:         h.rows,
		Data:         data,
		TemplatePath: h.templatePath,
	}, nil
}
