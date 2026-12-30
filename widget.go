package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// GroupMember is one widget's rendered data inside a group output.
type GroupMember struct {
	ID     string
	Title  string
	Data   any
	Fields map[string]any
	Err    string
}

type WidgetOutput struct {
	ID           string
	Title        string
	Cols, Rows   int
	Data         any
	Fields       map[string]any
	Members      []GroupMember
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

type groupWidget struct {
	id           string
	title        string
	cols         int
	rows         int
	templatePath string
	members      []Widget
}

func (w groupWidget) Name() string { return w.id }

func (w groupWidget) Fetch(ctx context.Context) (WidgetOutput, error) {
	// The outer fetchAll call already applies the request timeout; members
	// share that deadline and are fetched concurrently.
	results := fetchAll(ctx, w.members, 0)

	members := make([]GroupMember, len(results))
	for i, res := range results {
		member := GroupMember{ID: w.members[i].Name()}
		if res.Err != nil {
			member.Err = res.Err.Error()
		} else {
			member.ID = res.Output.ID
			member.Title = res.Output.Title
			member.Data = res.Output.Data
			member.Fields = res.Output.Fields
		}
		members[i] = member
	}

	return WidgetOutput{
		ID:           w.id,
		Title:        w.title,
		Cols:         w.cols,
		Rows:         w.rows,
		Members:      members,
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

			wctx := ctx
			if timeout > 0 {
				var cancel context.CancelFunc
				wctx, cancel = context.WithTimeout(ctx, timeout)
				defer cancel()
			}
			out, err := w.Fetch(wctx)
			results[i] = WidgetResult{Output: out, Err: err}
		}(i, w)
	}

	wg.Wait()
	return results
}
