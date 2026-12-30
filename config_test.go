package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testConfigYAML = `grid:
  columns: 12

connections:
  test:
    type: http
    base_url: http://example.invalid

groups:
  - id: demos
    display_name: Demos
    enabled: true
    cols: 6
    rows: 3
    template_path: templates/widgets/node_group.html
    widgets:
      - demo

widgets:
  - id: demo
    display_name: Demo
    enabled: true
    order: 1
    cols: 3
    rows: 2
    connection: test
    template_path: templates/widgets/demo.html
    config:
      path: /json
`

func writeTestConfig(t *testing.T, content string) (string, *AppConfig) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	return path, cfg
}

func TestConfigStoreUpdatePersistsAndReloads(t *testing.T) {
	path, cfg := writeTestConfig(t, testConfigYAML)
	configStore := NewConfigStore(path, cfg)

	err := configStore.Update(func(next *AppConfig) error {
		next.Grid.Columns = 8
		next.Widgets[0].DisplayName = "Updated"
		return nil
	})
	if err != nil {
		t.Fatalf("update store: %v", err)
	}

	snapshot := configStore.Get()
	if snapshot.Grid.Columns != 8 || snapshot.Widgets[0].DisplayName != "Updated" {
		t.Fatalf("unexpected snapshot: columns=%d name=%q", snapshot.Grid.Columns, snapshot.Widgets[0].DisplayName)
	}

	reloaded, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("reload file: %v", err)
	}
	if reloaded.Grid.Columns != 8 || reloaded.Widgets[0].DisplayName != "Updated" {
		t.Fatalf("file not persisted: columns=%d name=%q", reloaded.Grid.Columns, reloaded.Widgets[0].DisplayName)
	}

	// Invalid updates must not mutate the snapshot or file.
	err = configStore.Update(func(next *AppConfig) error {
		next.Grid.Columns = 4
		next.Widgets[0].Connection = "missing"
		return nil
	})
	if err == nil {
		t.Fatal("expected invalid update to fail")
	}
	if got := configStore.Get().Grid.Columns; got != 8 {
		t.Fatalf("columns after failed update = %d, want 8", got)
	}
	reloaded, err = LoadConfig(path)
	if err != nil {
		t.Fatalf("reload after failed update: %v", err)
	}
	if reloaded.Grid.Columns != 8 {
		t.Fatalf("file columns after failed update = %d, want 8", reloaded.Grid.Columns)
	}
}

func TestConfigStoreGetReloadsExternalEdits(t *testing.T) {
	path, cfg := writeTestConfig(t, testConfigYAML)
	configStore := NewConfigStore(path, cfg)

	edited := strings.Replace(testConfigYAML, "columns: 12", "columns: 10", 1)
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatalf("write external config: %v", err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatalf("chtimes: %v", err)
	}

	if got := configStore.Get().Grid.Columns; got != 10 {
		t.Fatalf("columns after external edit = %d, want 10", got)
	}
}

func TestConfigUIHandlers(t *testing.T) {
	path, cfg := writeTestConfig(t, testConfigYAML)
	store = NewConfigStore(path, cfg)

	postForm := func(handler http.HandlerFunc, target string, values url.Values, pathID string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(values.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if pathID != "" {
			req.SetPathValue("id", pathID)
		}
		rec := httptest.NewRecorder()
		handler(rec, req)
		return rec
	}

	// Render the config page.
	rec := httptest.NewRecorder()
	handleConfigPage(rec, httptest.NewRequest(http.MethodGet, "/config", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("config page status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"Widget configuration", "Demo", "demo", "templates/widgets/demo.html"} {
		if !strings.Contains(body, want) {
			t.Fatalf("config page missing %q", want)
		}
	}

	// Update grid columns.
	rec = postForm(handleGridUpdate, "/config/grid", url.Values{"columns": {"8"}}, "")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/config?updated=grid" {
		t.Fatalf("grid update: status=%d location=%q", rec.Code, rec.Header().Get("Location"))
	}
	if got := store.Get().Grid.Columns; got != 8 {
		t.Fatalf("grid columns = %d, want 8", got)
	}

	// Update an existing widget including YAML config and fields.
	updateForm := url.Values{
		"display_name":  {"Changed"},
		"enabled":       {"on"},
		"order":         {"2"},
		"cols":          {"4"},
		"rows":          {"3"},
		"connection":    {"test"},
		"template_path": {"templates/widgets/demo.html"},
		"config":        {"path: /json"},
		"fields":        {"title:\n  path: slideshow.title\n  type: string\n"},
	}
	rec = postForm(handleWidgetUpdate, "/config/widgets/demo", updateForm, "demo")
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("widget update status = %d body=%s", rec.Code, rec.Body.String())
	}
	updated := store.Get().Widgets[0]
	if updated.DisplayName != "Changed" || updated.Cols != 4 || updated.Fields["title"].Path != "slideshow.title" {
		t.Fatalf("unexpected updated widget: %+v", updated)
	}

	// Create a widget.
	createForm := url.Values{
		"id":            {"new-widget"},
		"display_name":  {"New"},
		"enabled":       {"on"},
		"order":         {"9"},
		"cols":          {"2"},
		"rows":          {"2"},
		"connection":    {"test"},
		"template_path": {"templates/widgets/demo.html"},
	}
	rec = postForm(handleWidgetCreate, "/config/widgets", createForm, "")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/config?updated=new-widget" {
		t.Fatalf("widget create: status=%d location=%q body=%s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
	if len(store.Get().Widgets) != 2 {
		t.Fatalf("widget count after create = %d, want 2", len(store.Get().Widgets))
	}

	// Duplicate creation fails without changing the file.
	rec = postForm(handleWidgetCreate, "/config/widgets", createForm, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("duplicate create status = %d, want 400", rec.Code)
	}

	// Deleting a widget also removes it from groups.
	rec = postForm(handleWidgetDelete, "/config/widgets/demo/delete", url.Values{}, "demo")
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("widget delete status = %d body=%s", rec.Code, rec.Body.String())
	}
	snapshot := store.Get()
	if len(snapshot.Widgets) != 1 || snapshot.Widgets[0].ID != "new-widget" {
		t.Fatalf("unexpected widgets after delete: %+v", snapshot.Widgets)
	}
	if len(snapshot.Groups) != 0 {
		t.Fatalf("empty group should be removed after deleting its only member: %+v", snapshot.Groups)
	}

	reloaded, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("reload file: %v", err)
	}
	if reloaded.Grid.Columns != 8 || len(reloaded.Widgets) != 1 || reloaded.Widgets[0].ID != "new-widget" {
		t.Fatalf("file not synced with handler updates: %+v", reloaded)
	}
}
