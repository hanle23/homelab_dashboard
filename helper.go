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

	for _, w := range cfg.Widgets {
		if !w.Enabled {
			continue
		}
		conn, ok := cfg.Connections[w.Connection]
		if !ok {
			return nil, fmt.Errorf("widget %s: unknown connection %q", w.ID, w.Connection)
		}
		items = append(items, ordered{
			order: w.Order,
			widget: httpWidget{
				id:           w.ID,
				title:        w.DisplayName,
				cols:         w.Cols,
				rows:         w.Rows,
				templatePath: w.TemplatePath,
				conn:         conn,
				config:       w.Config,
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
