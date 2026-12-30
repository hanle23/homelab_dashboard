package main

import (
	"fmt"
	"sort"
)

func widgetsFromConfig(cfg *AppConfig) ([]Widget, error) {
	type ordered struct {
		order  int
		widget Widget
	}
	var items []ordered
	sources := make(map[string]Source)

	buildWidget := func(w WidgetConfig) (Widget, error) {
		source, ok := sources[w.Connection]
		if !ok {
			conn, exists := cfg.Connections[w.Connection]
			if !exists {
				return nil, fmt.Errorf("widget %s: unknown connection %q", w.ID, w.Connection)
			}
			var err error
			source, err = newSource(conn)
			if err != nil {
				return nil, fmt.Errorf("widget %s: connection %q: %w", w.ID, w.Connection, err)
			}
			sources[w.Connection] = source
		}

		return sourceWidget{
			id:           w.ID,
			title:        w.DisplayName,
			cols:         w.Cols,
			rows:         w.Rows,
			templatePath: w.TemplatePath,
			source:       source,
			params:       w.Config,
			fields:       w.Fields,
		}, nil
	}

	widgetsByID := make(map[string]WidgetConfig, len(cfg.Widgets))
	for _, w := range cfg.Widgets {
		if w.ID == "" {
			return nil, fmt.Errorf("widget id is required")
		}
		if _, exists := widgetsByID[w.ID]; exists {
			return nil, fmt.Errorf("duplicate widget id %q", w.ID)
		}
		widgetsByID[w.ID] = w
	}

	groupIDs := make(map[string]bool)
	grouped := make(map[string]bool)

	for _, g := range cfg.Groups {
		if !g.Enabled {
			continue
		}
		if g.ID == "" {
			return nil, fmt.Errorf("group id is required")
		}
		if _, exists := widgetsByID[g.ID]; exists {
			return nil, fmt.Errorf("group %s: id conflicts with a widget id", g.ID)
		}
		if groupIDs[g.ID] {
			return nil, fmt.Errorf("duplicate group id %q", g.ID)
		}
		groupIDs[g.ID] = true
		if len(g.Widgets) == 0 {
			return nil, fmt.Errorf("group %s: widgets is required", g.ID)
		}

		members := make([]Widget, 0, len(g.Widgets))
		for _, id := range g.Widgets {
			wc, exists := widgetsByID[id]
			if !exists {
				return nil, fmt.Errorf("group %s: unknown widget %q", g.ID, id)
			}
			if !wc.Enabled {
				return nil, fmt.Errorf("group %s: widget %q is disabled", g.ID, id)
			}
			if grouped[id] {
				return nil, fmt.Errorf("group %s: widget %q already belongs to a group", g.ID, id)
			}
			grouped[id] = true
			member, err := buildWidget(wc)
			if err != nil {
				return nil, fmt.Errorf("group %s: %w", g.ID, err)
			}
			members = append(members, member)
		}

		items = append(items, ordered{
			order: g.Order,
			widget: groupWidget{
				id:           g.ID,
				title:        g.DisplayName,
				cols:         g.Cols,
				rows:         g.Rows,
				templatePath: g.TemplatePath,
				members:      members,
			},
		})
	}

	for _, w := range cfg.Widgets {
		if !w.Enabled || grouped[w.ID] {
			continue
		}
		widget, err := buildWidget(w)
		if err != nil {
			return nil, err
		}
		items = append(items, ordered{order: w.Order, widget: widget})
	}

	sort.SliceStable(items, func(i, j int) bool {
		return items[i].order < items[j].order
	})

	widgets := make([]Widget, len(items))
	for i, item := range items {
		widgets[i] = item.widget
	}
	return widgets, nil
}
