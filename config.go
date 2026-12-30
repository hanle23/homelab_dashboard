package main

import (
	"os"

	"gopkg.in/yaml.v3"
)

type AppConfig struct {
	Grid        GridConfig            `yaml:"grid"`
	Connections map[string]Connection `yaml:"connections"`
	Groups      []GroupConfig         `yaml:"groups"`
	Widgets     []WidgetConfig        `yaml:"widgets"`
}

type GridConfig struct {
	Columns int `yaml:"columns"`
}

type Connection struct {
	Type    string     `yaml:"type"`
	BaseURL string     `yaml:"base_url"`
	Auth    AuthConfig `yaml:"auth"`
}

type AuthConfig struct {
	Type         string `yaml:"type"`
	Header       string `yaml:"header"`
	Value        string `yaml:"value"`
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	TokenURL     string `yaml:"token_url"`
}

type WidgetConfig struct {
	ID           string               `yaml:"id"`
	DisplayName  string               `yaml:"display_name"`
	Enabled      bool                 `yaml:"enabled"`
	Order        int                  `yaml:"order"`
	Cols         int                  `yaml:"cols"`
	Rows         int                  `yaml:"rows"`
	Connection   string               `yaml:"connection"`
	Config       map[string]any       `yaml:"config"`
	Fields       map[string]FieldSpec `yaml:"fields"`
	TemplatePath string               `yaml:"template_path"`
}

// GroupConfig defines a tile that renders several widgets together. Widgets
// lists the member widget IDs in display order.
type GroupConfig struct {
	ID           string   `yaml:"id"`
	DisplayName  string   `yaml:"display_name"`
	Enabled      bool     `yaml:"enabled"`
	Order        int      `yaml:"order"`
	Cols         int      `yaml:"cols"`
	Rows         int      `yaml:"rows"`
	TemplatePath string   `yaml:"template_path"`
	Widgets      []string `yaml:"widgets"`
}

// FieldSpec describes how to extract one value from the source response for a
// widget template. Path uses gjson path syntax and is evaluated against the
// JSON response. Regex is an optional transform applied to the selected value.
type FieldSpec struct {
	Path    string `yaml:"path"`
	Type    string `yaml:"type"`
	Regex   string `yaml:"regex"`
	Group   int    `yaml:"group"`
	Default any    `yaml:"default"`
}

func LoadConfig(path string) (*AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg AppConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
