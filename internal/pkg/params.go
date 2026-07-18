package pkg

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// ParseParamArg parses a "key=value" string from a CLI flag.
func ParseParamArg(s string) (string, string, error) {
	idx := strings.Index(s, "=")
	if idx == -1 {
		return "", "", fmt.Errorf("invalid param %q: expected key=value", s)
	}
	key := strings.TrimSpace(s[:idx])
	val := s[idx+1:]
	if key == "" {
		return "", "", fmt.Errorf("invalid param %q: empty key", s)
	}
	return key, val, nil
}

// ValidateParam checks that value conforms to param.Type.
// Empty type or "string" accepts any value; "int" must parse as integer; "bool" as bool.
func ValidateParam(param PackageParam, value string) error {
	switch param.Type {
	case "", "string":
		return nil
	case "int":
		if _, err := strconv.Atoi(value); err != nil {
			return fmt.Errorf("param %q: expected int, got %q", param.Name, value)
		}
	case "bool":
		if _, err := strconv.ParseBool(value); err != nil {
			return fmt.Errorf("param %q: expected bool (true/false), got %q", param.Name, value)
		}
	default:
		return fmt.Errorf("param %q: unknown type %q (allowed: string, int, bool)", param.Name, param.Type)
	}
	return nil
}

// ResolveParams merges provided values with defaults and prompts for missing required params.
// If interactive is false and a required param is missing, returns an error.
func ResolveParams(params []PackageParam, provided map[string]string, interactive bool) (map[string]string, error) {
	resolved := make(map[string]string)

	// Detect unknown keys in provided
	known := make(map[string]bool)
	for _, p := range params {
		known[p.Name] = true
	}
	for k := range provided {
		if !known[k] {
			return nil, fmt.Errorf("unknown param %q (package does not declare it)", k)
		}
	}

	reader := bufio.NewReader(os.Stdin)
	for _, p := range params {
		val, ok := provided[p.Name]
		if !ok {
			val = p.Default
		}

		if val == "" && p.Required {
			if !interactive {
				return nil, fmt.Errorf("missing required param %q", p.Name)
			}
			prompt := fmt.Sprintf("  %s", p.Name)
			if p.Description != "" {
				prompt += " (" + p.Description + ")"
			}
			if p.Type != "" && p.Type != "string" {
				prompt += " [" + p.Type + "]"
			}
			fmt.Fprintf(os.Stderr, "%s: ", prompt)
			line, err := reader.ReadString('\n')
			if err != nil {
				return nil, fmt.Errorf("reading param %q: %w", p.Name, err)
			}
			val = strings.TrimRight(line, "\r\n")
			if val == "" {
				return nil, fmt.Errorf("param %q is required", p.Name)
			}
		}

		if val != "" {
			if err := ValidateParam(p, val); err != nil {
				return nil, err
			}
		}
		resolved[p.Name] = val
	}
	return resolved, nil
}

// FormatParamsSection produces a markdown section listing resolved parameters,
// suitable for prepending to the package body when invoking Claude.
func FormatParamsSection(params []PackageParam, values map[string]string) string {
	if len(params) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("# Input Parameters\n\n")
	sb.WriteString("The user has provided the following parameters for this package. ")
	sb.WriteString("Use them to guide your execution.\n\n")

	// Preserve declared order
	for _, p := range params {
		v := values[p.Name]
		if v == "" {
			v = "(not provided)"
		}
		sb.WriteString(fmt.Sprintf("- **%s**: %s\n", p.Name, v))
	}
	sb.WriteString("\n---\n\n")
	return sb.String()
}

// SortedParamKeys returns param keys in their declared order.
func SortedParamKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
