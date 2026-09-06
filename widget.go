package main

import (
	"context"
	"sync"
	"time"
)

type WidgetOutput struct {
	ID           string
	Title        string
	Cols, Rows   int
	Data         any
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
