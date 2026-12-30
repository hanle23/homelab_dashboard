package main

import (
	"encoding/json"
	"testing"
)

func TestMapFields(t *testing.T) {
	var data any
	if err := json.Unmarshal([]byte(`{
		"data": {
			"result": [
				{
					"metric": {"nodename": "k3s-node1", "instance": "10.0.0.74:9100"},
					"value": [1798568921.06, "42.5"]
				}
			],
			"status": "success"
		}
	}`), &data); err != nil {
		t.Fatalf("unmarshal sample: %v", err)
	}

	specs := map[string]FieldSpec{
		"node": {
			Path:  "data.result.0.metric.instance",
			Type:  "string",
			Regex: `^([^:]+)`,
			Group: 1,
		},
		"cpu": {
			Path: "data.result.0.value.1",
			Type: "number",
		},
		"status": {
			Path: "data.status",
		},
		"missing": {
			Path:    "data.nope",
			Default: "fallback",
		},
	}

	fields, err := mapFields(data, specs)
	if err != nil {
		t.Fatalf("mapFields: %v", err)
	}
	if got := fields["node"]; got != "10.0.0.74" {
		t.Fatalf("node = %v, want 10.0.0.74", got)
	}
	if got, ok := fields["cpu"].(float64); !ok || got != 42.5 {
		t.Fatalf("cpu = %#v, want 42.5", fields["cpu"])
	}
	if got := fields["status"]; got != "success" {
		t.Fatalf("status = %v, want success", got)
	}
	if got := fields["missing"]; got != "fallback" {
		t.Fatalf("missing = %v, want fallback", got)
	}
}

func TestMapFieldsErrors(t *testing.T) {
	data := map[string]any{"value": "hello"}

	tests := []struct {
		name string
		spec FieldSpec
	}{
		{name: "missing path", spec: FieldSpec{Path: "nope"}},
		{name: "empty path", spec: FieldSpec{}},
		{name: "invalid regex", spec: FieldSpec{Path: "value", Regex: "["}},
		{name: "regex no match", spec: FieldSpec{Path: "value", Regex: `\d+`}},
		{name: "invalid number", spec: FieldSpec{Path: "value", Type: "number"}},
		{name: "unsupported type", spec: FieldSpec{Path: "value", Type: "object"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := mapFields(data, map[string]FieldSpec{"f": tc.spec}); err == nil {
				t.Fatalf("expected error for %+v", tc.spec)
			}
		})
	}
}
