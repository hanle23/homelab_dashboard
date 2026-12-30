package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type widgetFormView struct {
	WidgetConfig
	ConfigYAML string
	FieldsYAML string
	Open       bool
}

type configPageView struct {
	Columns     int
	Connections []string
	Widgets     []widgetFormView
	Groups      []GroupConfig
	Message     string
	Error       string
}

func handleConfigPage(w http.ResponseWriter, r *http.Request) {
	cfg := store.Get()
	message := ""
	openID := ""
	switch updated := r.URL.Query().Get("updated"); updated {
	case "":
	case "grid":
		message = "Grid updated."
	case "deleted":
		message = "Widget deleted."
	default:
		message = fmt.Sprintf("Widget %q saved.", updated)
		openID = updated
	}
	renderConfigPage(w, cfg, http.StatusOK, message, "", openID)
}

func handleGridUpdate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		renderConfigError(w, http.StatusBadRequest, err.Error(), "")
		return
	}
	columns, err := formInt(r, "columns")
	if err != nil {
		renderConfigError(w, http.StatusBadRequest, err.Error(), "")
		return
	}
	if columns < 1 {
		renderConfigError(w, http.StatusBadRequest, "columns must be at least 1", "")
		return
	}

	err = store.Update(func(cfg *AppConfig) error {
		cfg.Grid.Columns = columns
		return nil
	})
	if err != nil {
		renderConfigError(w, http.StatusBadRequest, err.Error(), "")
		return
	}
	http.Redirect(w, r, "/config?updated=grid", http.StatusSeeOther)
}

func handleWidgetCreate(w http.ResponseWriter, r *http.Request) {
	widget, err := parseWidgetForm(r)
	if err != nil {
		renderConfigError(w, http.StatusBadRequest, err.Error(), "")
		return
	}
	if widget.ID == "" {
		renderConfigError(w, http.StatusBadRequest, "id is required", "")
		return
	}

	err = store.Update(func(cfg *AppConfig) error {
		if findWidgetIndex(cfg, widget.ID) >= 0 {
			return fmt.Errorf("widget %q already exists", widget.ID)
		}
		if err := validateWidgetConnection(cfg, widget); err != nil {
			return err
		}
		cfg.Widgets = append(cfg.Widgets, widget)
		return nil
	})
	if err != nil {
		renderConfigError(w, http.StatusBadRequest, err.Error(), "")
		return
	}
	http.Redirect(w, r, "/config?updated="+url.QueryEscape(widget.ID), http.StatusSeeOther)
}

func handleWidgetUpdate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	widget, err := parseWidgetForm(r)
	if err != nil {
		renderConfigError(w, http.StatusBadRequest, err.Error(), id)
		return
	}
	widget.ID = id

	err = store.Update(func(cfg *AppConfig) error {
		idx := findWidgetIndex(cfg, id)
		if idx < 0 {
			return fmt.Errorf("widget %q not found", id)
		}
		if err := validateWidgetConnection(cfg, widget); err != nil {
			return err
		}
		cfg.Widgets[idx] = widget
		return nil
	})
	if err != nil {
		renderConfigError(w, http.StatusBadRequest, err.Error(), id)
		return
	}
	http.Redirect(w, r, "/config?updated="+url.QueryEscape(id), http.StatusSeeOther)
}

func handleWidgetDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := store.Update(func(cfg *AppConfig) error {
		idx := findWidgetIndex(cfg, id)
		if idx < 0 {
			return fmt.Errorf("widget %q not found", id)
		}
		cfg.Widgets = append(cfg.Widgets[:idx], cfg.Widgets[idx+1:]...)

		// Drop the deleted widget from groups and remove groups left empty.
		groups := cfg.Groups[:0]
		for _, g := range cfg.Groups {
			members := g.Widgets[:0]
			for _, memberID := range g.Widgets {
				if memberID != id {
					members = append(members, memberID)
				}
			}
			g.Widgets = members
			if len(g.Widgets) > 0 {
				groups = append(groups, g)
			}
		}
		cfg.Groups = groups
		return nil
	})
	if err != nil {
		renderConfigError(w, http.StatusBadRequest, err.Error(), "")
		return
	}
	http.Redirect(w, r, "/config?updated=deleted", http.StatusSeeOther)
}

func parseWidgetForm(r *http.Request) (WidgetConfig, error) {
	if err := r.ParseForm(); err != nil {
		return WidgetConfig{}, fmt.Errorf("parse form: %w", err)
	}

	order, err := formInt(r, "order")
	if err != nil {
		return WidgetConfig{}, err
	}
	cols, err := formInt(r, "cols")
	if err != nil {
		return WidgetConfig{}, err
	}
	rows, err := formInt(r, "rows")
	if err != nil {
		return WidgetConfig{}, err
	}

	widget := WidgetConfig{
		ID:           strings.TrimSpace(r.FormValue("id")),
		DisplayName:  strings.TrimSpace(r.FormValue("display_name")),
		Enabled:      r.FormValue("enabled") != "",
		Order:        order,
		Cols:         cols,
		Rows:         rows,
		Connection:   strings.TrimSpace(r.FormValue("connection")),
		TemplatePath: strings.TrimSpace(r.FormValue("template_path")),
	}
	if widget.Cols < 1 {
		return WidgetConfig{}, fmt.Errorf("cols must be at least 1")
	}
	if widget.Rows < 1 {
		return WidgetConfig{}, fmt.Errorf("rows must be at least 1")
	}
	if widget.Connection == "" {
		return WidgetConfig{}, fmt.Errorf("connection is required")
	}

	if raw := strings.TrimSpace(r.FormValue("config")); raw != "" {
		var values map[string]any
		if err := yaml.Unmarshal([]byte(raw), &values); err != nil {
			return WidgetConfig{}, fmt.Errorf("config YAML: %w", err)
		}
		if len(values) > 0 {
			widget.Config = values
		}
	}
	if raw := strings.TrimSpace(r.FormValue("fields")); raw != "" {
		var fields map[string]FieldSpec
		if err := yaml.Unmarshal([]byte(raw), &fields); err != nil {
			return WidgetConfig{}, fmt.Errorf("fields YAML: %w", err)
		}
		if len(fields) > 0 {
			widget.Fields = fields
		}
	}
	return widget, nil
}

func formInt(r *http.Request, name string) (int, error) {
	raw := strings.TrimSpace(r.FormValue(name))
	if raw == "" {
		return 0, fmt.Errorf("%s is required", name)
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a whole number", name)
	}
	return value, nil
}

func validateWidgetConnection(cfg *AppConfig, widget WidgetConfig) error {
	if _, exists := cfg.Connections[widget.Connection]; !exists {
		return fmt.Errorf("unknown connection %q", widget.Connection)
	}
	return nil
}

func findWidgetIndex(cfg *AppConfig, id string) int {
	for i, widget := range cfg.Widgets {
		if widget.ID == id {
			return i
		}
	}
	return -1
}

func renderConfigPage(w http.ResponseWriter, cfg *AppConfig, status int, message, errorMessage, openID string) {
	connections := make([]string, 0, len(cfg.Connections))
	for name := range cfg.Connections {
		connections = append(connections, name)
	}
	sort.Strings(connections)

	widgets := make([]widgetFormView, 0, len(cfg.Widgets))
	for _, widget := range cfg.Widgets {
		widgets = append(widgets, widgetFormView{
			WidgetConfig: widget,
			ConfigYAML:   yamlValue(widget.Config),
			FieldsYAML:   yamlValue(widget.Fields),
			Open:         widget.ID == openID,
		})
	}

	view := configPageView{
		Columns:     cfg.Grid.Columns,
		Connections: connections,
		Widgets:     widgets,
		Groups:      cfg.Groups,
		Message:     message,
		Error:       errorMessage,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := configTmpl.Execute(w, view); err != nil {
		log.Printf("render config page: %v", err)
	}
}

func renderConfigError(w http.ResponseWriter, status int, message, openID string) {
	renderConfigPage(w, store.Get(), status, "", message, openID)
}

func yamlValue(v any) string {
	if v == nil {
		return ""
	}
	data, err := yaml.Marshal(v)
	if err != nil {
		return ""
	}
	out := strings.TrimSpace(string(data))
	if out == "null" || out == "{}" {
		return ""
	}
	return out
}
