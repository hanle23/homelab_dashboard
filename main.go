package main

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"
)

var (
	tmpl      = template.Must(template.ParseFiles("templates/index.html"))
	fragTmpl  = template.Must(template.ParseFiles("templates/fragment.html"))
	app       *AppConfig
)

type Tile struct {
	HTML template.HTML
	Cols int
	Rows int
	Err  string
}

func renderTiles(results []WidgetResult) []Tile {
	tiles := make([]Tile, len(results))
	for i, res := range results {
		if res.Err != nil {
			tiles[i] = Tile{
				Cols: res.Output.Cols,
				Rows: res.Output.Rows,
				Err:  res.Err.Error(),
			}
			continue
		}

		t, err := template.ParseFiles(res.Output.TemplatePath)
		if err != nil {
			tiles[i] = Tile{
				Cols: res.Output.Cols,
				Rows: res.Output.Rows,
				Err:  fmt.Sprintf("template: %v", err),
			}
			continue
		}

		var buf bytes.Buffer
		if err := t.Execute(&buf, res.Output); err != nil {
			tiles[i] = Tile{
				Cols: res.Output.Cols,
				Rows: res.Output.Rows,
				Err:  fmt.Sprintf("execute: %v", err),
			}
			continue
		}

		tiles[i] = Tile{
			HTML: template.HTML(buf.String()),
			Cols: res.Output.Cols,
			Rows: res.Output.Rows,
		}
	}
	return tiles
}

func fetchTiles(ctx context.Context) ([]Tile, error) {
	widgets, err := widgetsFromConfig(app)
	if err != nil {
		return nil, err
	}
	results := fetchAll(ctx, widgets, 3*time.Second)
	return renderTiles(results), nil
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	tiles, err := fetchTiles(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := struct {
		Title   string
		Columns int
		Tiles   []Tile
	}{
		Title:   "Homelab Dashboard",
		Columns: app.Grid.Columns,
		Tiles:   tiles,
	}

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleWidgets(w http.ResponseWriter, r *http.Request) {
	tiles, err := fetchTiles(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := struct {
		Tiles []Tile
	}{
		Tiles: tiles,
	}

	if err := fragTmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		path = "config.yaml"
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	app = cfg
	log.Printf("loaded %d widgets, %d connections", len(cfg.Widgets), len(cfg.Connections))

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/widgets", handleWidgets)
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
