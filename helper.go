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

	for _, w := range cfg.Widgets {
		if !w.Enabled {
			continue
		}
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

		items = append(items, ordered{
			order: w.Order,
			widget: sourceWidget{
				id:           w.ID,
				title:        w.DisplayName,
				cols:         w.Cols,
				rows:         w.Rows,
				templatePath: w.TemplatePath,
				source:       source,
				params:       w.Config,
				fields:       w.Fields,
			},
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].order < items[j].order
	})

	widgets := make([]Widget, len(items))
	for i, item := range items {
		widgets[i] = item.widget
	}
	return widgets, nil
}
