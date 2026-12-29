package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type WidgetOutput struct {
	ID           string
	Title        string
	Cols, Rows   int
	Data         any
	Fields       map[string]any
	TemplatePath string
}

type Widget interface {
	Name() string
	Fetch(ctx context.Context) (WidgetOutput, error)
}

type WidgetResult struct {
	Output WidgetOutput
	Err    error
}

type sourceWidget struct {
	id           string
	title        string
	cols         int
	rows         int
	templatePath string
	source       Source
	params       map[string]any
	fields       map[string]FieldSpec
}

func (w sourceWidget) Name() string { return w.id }

func (w sourceWidget) Fetch(ctx context.Context) (WidgetOutput, error) {
	data, err := w.source.Fetch(ctx, w.params)
	if err != nil {
		return WidgetOutput{}, fmt.Errorf("widget %s: %w", w.id, err)
	}

	fields, err := mapFields(data, w.fields)
	if err != nil {
		return WidgetOutput{}, fmt.Errorf("widget %s: %w", w.id, err)
	}

	return WidgetOutput{
		ID:           w.id,
		Title:        w.title,
		Cols:         w.cols,
		Rows:         w.rows,
		Data:         data,
		Fields:       fields,
		TemplatePath: w.templatePath,
	}, nil
}

func fetchAll(ctx context.Context, widgets []Widget, timeout time.Duration) []WidgetResult {
	results := make([]WidgetResult, len(widgets))
	var wg sync.WaitGroup

	for i, w := range widgets {
		wg.Add(1)
		go func(i int, w Widget) {
			defer wg.Done()

			wctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			out, err := w.Fetch(wctx)
			results[i] = WidgetResult{Output: out, Err: err}
		}(i, w)
	}

	wg.Wait()
	return results
}
