package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
)

// mapFields extracts named fields from a decoded JSON response using the
// selectors configured on a widget. Optional regex transforms operate on the
// selected value and can pick a capture group. If a selector is missing and a
// default is configured, the default is used instead of failing the widget.
func mapFields(data any, specs map[string]FieldSpec) (map[string]any, error) {
	if len(specs) == 0 {
		return nil, nil
	}

	raw, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("marshal source data: %w", err)
	}

	fields := make(map[string]any, len(specs))
	for name, spec := range specs {
		if spec.Path == "" {
			return nil, fmt.Errorf("field %q: path is required", name)
		}

		result := gjson.GetBytes(raw, spec.Path)
		if !result.Exists() {
			if spec.Default != nil {
				fields[name] = spec.Default
				continue
			}
			return nil, fmt.Errorf("field %q: path %q not found", name, spec.Path)
		}

		value := result.Value()
		if spec.Regex != "" {
			re, err := regexp.Compile(spec.Regex)
			if err != nil {
				return nil, fmt.Errorf("field %q: invalid regex: %w", name, err)
			}

			matches := re.FindStringSubmatch(fmt.Sprint(value))
			if len(matches) == 0 || spec.Group < 0 || spec.Group >= len(matches) {
				if spec.Default != nil {
					fields[name] = spec.Default
					continue
				}
				return nil, fmt.Errorf("field %q: regex %q did not match %q", name, spec.Regex, fmt.Sprint(value))
			}
			value = matches[spec.Group]
		}

		value, err = convertFieldValue(name, spec.Type, value)
		if err != nil {
			return nil, err
		}
		fields[name] = value
	}

	return fields, nil
}

func convertFieldValue(name, fieldType string, value any) (any, error) {
	switch strings.ToLower(strings.TrimSpace(fieldType)) {
	case "":
		return value, nil
	case "string":
		return fmt.Sprint(value), nil
	case "number":
		n, err := strconv.ParseFloat(fmt.Sprint(value), 64)
		if err != nil {
			return nil, fmt.Errorf("field %q: convert %q to number: %w", name, fmt.Sprint(value), err)
		}
		return n, nil
	case "bool":
		b, err := strconv.ParseBool(fmt.Sprint(value))
		if err != nil {
			return nil, fmt.Errorf("field %q: convert %q to bool: %w", name, fmt.Sprint(value), err)
		}
		return b, nil
	default:
		return nil, fmt.Errorf("field %q: unsupported type %q", name, fieldType)
	}
}
