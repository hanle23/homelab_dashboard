package main

import (
	"gopkg.in/yaml.v3"
	"os"
)

type AppConfig struct {
	Grid        GridConfig            `yaml:"grid"`
	Connections map[string]Connection `yaml:"connections"`
	Widgets     []WidgetConfig        `yaml:"widgets"`
}

type GridConfig struct {
	Columns int `yaml:"columns"`
}

type Connection struct {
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
	ID           string         `yaml:"id"`
	DisplayName  string         `yaml:"display_name"`
	Enabled      bool           `yaml:"enabled"`
	Order        int            `yaml:"order"`
	Cols         int            `yaml:"cols"`
	Rows         int            `yaml:"rows"`
	Connection   string         `yaml:"connection"`
	Config       map[string]any `yaml:"config"`
	TemplatePath string         `yaml:"template_path"`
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
