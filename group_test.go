package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeWidget struct {
	id  string
	out WidgetOutput
	err error
}

func (f fakeWidget) Name() string { return f.id }

func (f fakeWidget) Fetch(context.Context) (WidgetOutput, error) {
	return f.out, f.err
}

func TestWidgetsFromConfigGrouping(t *testing.T) {
	cfg := &AppConfig{
		Connections: map[string]Connection{
			"test": {Type: "http", BaseURL: "http://example.invalid"},
		},
		Widgets: []WidgetConfig{
			{ID: "node1", Enabled: true, Order: 2, Connection: "test", Config: map[string]any{"path": "/one"}},
			{ID: "node2", Enabled: true, Order: 3, Connection: "test", Config: map[string]any{"path": "/two"}},
			{ID: "standalone", Enabled: true, Order: 1, Connection: "test", Config: map[string]any{"path": "/three"}},
		},
		Groups: []GroupConfig{
			{
				ID:           "nodes",
				DisplayName:  "Nodes",
				Enabled:      true,
				Order:        0,
				Cols:         6,
				Rows:         2,
				TemplatePath: "templates/widgets/node_group.html",
				Widgets:      []string{"node1", "node2"},
			},
		},
	}

	widgets, err := widgetsFromConfig(cfg)
	if err != nil {
		t.Fatalf("widgetsFromConfig: %v", err)
	}
	if len(widgets) != 2 {
		t.Fatalf("got %d widgets, want 2", len(widgets))
	}
	if widgets[0].Name() != "nodes" || widgets[1].Name() != "standalone" {
		t.Fatalf("widget order = [%s, %s], want [nodes, standalone]", widgets[0].Name(), widgets[1].Name())
	}

	group, ok := widgets[0].(groupWidget)
	if !ok {
		t.Fatalf("widgets[0] is %T, want groupWidget", widgets[0])
	}
	if group.title != "Nodes" || group.cols != 6 || group.rows != 2 {
		t.Fatalf("unexpected group metadata: %+v", group)
	}
	if len(group.members) != 2 || group.members[0].Name() != "node1" || group.members[1].Name() != "node2" {
		t.Fatalf("unexpected group members: %+v", group.members)
	}
}

func TestWidgetsFromConfigDisabledGroupLeavesMembersStandalone(t *testing.T) {
	cfg := &AppConfig{
		Connections: map[string]Connection{
			"test": {Type: "http", BaseURL: "http://example.invalid"},
		},
		Widgets: []WidgetConfig{
			{ID: "node1", Enabled: true, Order: 2, Connection: "test"},
			{ID: "node2", Enabled: true, Order: 1, Connection: "test"},
		},
		Groups: []GroupConfig{
			{ID: "nodes", Enabled: false, Widgets: []string{"node1", "node2"}},
		},
	}

	widgets, err := widgetsFromConfig(cfg)
	if err != nil {
		t.Fatalf("widgetsFromConfig: %v", err)
	}
	if len(widgets) != 2 {
		t.Fatalf("got %d widgets, want 2", len(widgets))
	}
	if widgets[0].Name() != "node2" || widgets[1].Name() != "node1" {
		t.Fatalf("widget order = [%s, %s], want [node2, node1]", widgets[0].Name(), widgets[1].Name())
	}
}

func TestWidgetsFromConfigGroupErrors(t *testing.T) {
	base := func() *AppConfig {
		return &AppConfig{
			Connections: map[string]Connection{
				"test": {Type: "http", BaseURL: "http://example.invalid"},
			},
			Widgets: []WidgetConfig{
				{ID: "node1", Enabled: true, Connection: "test"},
				{ID: "node2", Enabled: true, Connection: "test"},
				{ID: "off", Enabled: false, Connection: "test"},
			},
		}
	}

	tests := []struct {
		name   string
		mutate func(*AppConfig)
	}{
		{
			name: "unknown member",
			mutate: func(cfg *AppConfig) {
				cfg.Groups = []GroupConfig{{ID: "g", Enabled: true, Widgets: []string{"missing"}}}
			},
		},
		{
			name: "disabled member",
			mutate: func(cfg *AppConfig) {
				cfg.Groups = []GroupConfig{{ID: "g", Enabled: true, Widgets: []string{"off"}}}
			},
		},
		{
			name: "empty group",
			mutate: func(cfg *AppConfig) {
				cfg.Groups = []GroupConfig{{ID: "g", Enabled: true}}
			},
		},
		{
			name: "duplicate membership",
			mutate: func(cfg *AppConfig) {
				cfg.Groups = []GroupConfig{
					{ID: "g1", Enabled: true, Widgets: []string{"node1"}},
					{ID: "g2", Enabled: true, Widgets: []string{"node1"}},
				}
			},
		},
		{
			name: "group id conflicts with widget id",
			mutate: func(cfg *AppConfig) {
				cfg.Groups = []GroupConfig{{ID: "node1", Enabled: true, Widgets: []string{"node2"}}}
			},
		},
		{
			name: "duplicate group id",
			mutate: func(cfg *AppConfig) {
				cfg.Groups = []GroupConfig{
					{ID: "g", Enabled: true, Widgets: []string{"node1"}},
					{ID: "g", Enabled: true, Widgets: []string{"node2"}},
				}
			},
		},
		{
			name: "duplicate widget id",
			mutate: func(cfg *AppConfig) {
				cfg.Widgets = append(cfg.Widgets, WidgetConfig{ID: "node1", Enabled: true, Connection: "test"})
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base()
			tc.mutate(cfg)
			if _, err := widgetsFromConfig(cfg); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestGroupWidgetFetchMergesMembersAndErrors(t *testing.T) {
	group := groupWidget{
		id:    "nodes",
		title: "Nodes",
		cols:  6,
		rows:  2,
		members: []Widget{
			fakeWidget{
				id: "node1",
				out: WidgetOutput{
					ID:     "node1",
					Title:  "k3s-node1",
					Data:   map[string]any{"up": true},
					Fields: map[string]any{"cpu": 12.5},
				},
			},
			fakeWidget{id: "node2", err: errors.New("boom")},
		},
	}

	out, err := group.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if out.ID != "nodes" || out.Title != "Nodes" || out.Cols != 6 || out.Rows != 2 {
		t.Fatalf("unexpected group output: %+v", out)
	}
	if len(out.Members) != 2 {
		t.Fatalf("got %d members, want 2", len(out.Members))
	}

	first := out.Members[0]
	if first.ID != "node1" || first.Title != "k3s-node1" || first.Err != "" {
		t.Fatalf("unexpected first member: %+v", first)
	}
	if first.Fields["cpu"] != 12.5 {
		t.Fatalf("first member cpu = %v, want 12.5", first.Fields["cpu"])
	}

	second := out.Members[1]
	if second.ID != "node2" || second.Err != "boom" {
		t.Fatalf("unexpected second member: %+v", second)
	}
}

func TestNodeGroupTemplateRendering(t *testing.T) {
	results := []WidgetResult{
		{
			Output: WidgetOutput{
				ID:           "nodes",
				Title:        "Nodes",
				Cols:         6,
				Rows:         2,
				TemplatePath: "templates/widgets/node_group.html",
				Members: []GroupMember{
					{
						ID:    "node1",
						Title: "k3s-node1",
						Fields: map[string]any{
							"up":     true,
							"node":   "k3s-node1",
							"cpu":    12.5,
							"memory": 40.0,
							"disk":   55.5,
							"load":   0.42,
						},
					},
					{ID: "node2", Err: "widget node2: unavailable"},
				},
			},
		},
	}

	tiles := renderTiles(results)
	if len(tiles) != 1 {
		t.Fatalf("got %d tiles, want 1", len(tiles))
	}
	if tiles[0].Err != "" {
		t.Fatalf("tile error: %s", tiles[0].Err)
	}
	html := string(tiles[0].HTML)
	for _, want := range []string{"Nodes", "k3s-node1", "node-status-up", "12.5", "widget node2: unavailable"} {
		if !strings.Contains(html, want) {
			t.Fatalf("rendered group missing %q:\n%s", want, html)
		}
	}
}
