package pkg

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"text/template"
)

// RenderParams substitutes param values into the package body using Go's text/template.
// Placeholders in the body use {{.param_name}} syntax.
// Returns an error if the template is malformed or a required key is missing.
func RenderParams(body string, values map[string]string) (string, error) {
	if len(values) == 0 {
		return body, nil
	}

	// Convert map[string]string to map[string]any so template can access values.
	data := make(map[string]any, len(values))
	for k, v := range values {
		data[k] = v
	}

	tmpl, err := template.New("pkg").Option("missingkey=error").Parse(body)
	if err != nil {
		return "", fmt.Errorf("invalid template in package body: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("template rendering failed: %w", err)
	}
	return buf.String(), nil
}

// ValidateParamValue checks that a string value is valid for the declared type.
// Supported types: "string" (default), "int", "bool".
func ValidateParamValue(p PackageParam, value string) error {
	switch strings.ToLower(p.Type) {
	case "", "string":
		return nil
	case "int":
		if _, err := strconv.Atoi(value); err != nil {
			return fmt.Errorf("param %q must be an integer, got %q", p.Name, value)
		}
	case "bool":
		if _, err := strconv.ParseBool(value); err != nil {
			return fmt.Errorf("param %q must be true/false, got %q", p.Name, value)
		}
	default:
		return fmt.Errorf("param %q has unknown type %q (supported: string, int, bool)", p.Name, p.Type)
	}
	return nil
}
