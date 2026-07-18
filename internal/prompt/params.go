package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

// CollectParams resolves final values for all declared package params.
// `provided` comes from --param flags (key=value). Missing required params
// are requested interactively; optional params fall back to their defaults.
func CollectParams(params []pkg.PackageParam, provided map[string]string) (map[string]string, error) {
	if len(params) == 0 {
		return provided, nil
	}

	result := make(map[string]string, len(params))
	reader := bufio.NewReader(os.Stdin)

	for _, p := range params {
		// Already provided via --param flag
		if val, ok := provided[p.Name]; ok {
			if err := pkg.ValidateParamValue(p, val); err != nil {
				return nil, err
			}
			result[p.Name] = val
			continue
		}

		// Use default if available and not required
		if !p.Required && p.Default != "" {
			result[p.Name] = p.Default
			continue
		}

		// Must prompt
		if p.Required {
			val, err := promptRequired(reader, p)
			if err != nil {
				return nil, err
			}
			result[p.Name] = val
		} else {
			// Optional with no default — prompt with empty allowed
			val, err := promptOptional(reader, p)
			if err != nil {
				return nil, err
			}
			if val != "" {
				result[p.Name] = val
			}
		}
	}

	return result, nil
}

func promptRequired(reader *bufio.Reader, p pkg.PackageParam) (string, error) {
	for {
		label := p.Name
		if p.Description != "" {
			label = fmt.Sprintf("%s (%s)", p.Name, p.Description)
		}
		if p.Type != "" && p.Type != "string" {
			label += fmt.Sprintf(" [%s]", p.Type)
		}
		fmt.Fprintf(os.Stderr, "  ? %s: ", label)
		_ = os.Stderr.Sync()

		line, err := reader.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("reading param %q: %w", p.Name, err)
		}
		val := strings.TrimSpace(line)
		if val == "" {
			fmt.Fprintf(os.Stderr, "    [!!] %q is required — please enter a value\n", p.Name)
			continue
		}
		if err := pkg.ValidateParamValue(p, val); err != nil {
			fmt.Fprintf(os.Stderr, "    [!!] %v\n", err)
			continue
		}
		return val, nil
	}
}

func promptOptional(reader *bufio.Reader, p pkg.PackageParam) (string, error) {
	label := p.Name
	if p.Description != "" {
		label = fmt.Sprintf("%s (%s)", p.Name, p.Description)
	}
	fmt.Fprintf(os.Stderr, "  ? %s (optional, press Enter to skip): ", label)
	_ = os.Stderr.Sync()

	line, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("reading param %q: %w", p.Name, err)
	}
	val := strings.TrimSpace(line)
	if val == "" {
		return "", nil
	}
	if err := pkg.ValidateParamValue(p, val); err != nil {
		return "", err
	}
	return val, nil
}

// PrintParams renders the params section for the approval screen.
func PrintParams(params []pkg.PackageParam) {
	if len(params) == 0 {
		return
	}
	w := os.Stderr
	fmt.Fprintln(w, "\n  Parameters:")
	for _, p := range params {
		req := "optional"
		if p.Required {
			req = "required"
		}
		typ := p.Type
		if typ == "" {
			typ = "string"
		}
		line := fmt.Sprintf("    [*] %-20s %-8s %s", p.Name, typ, req)
		if p.Default != "" {
			line += fmt.Sprintf(" (default: %s)", p.Default)
		}
		if p.Description != "" {
			line += fmt.Sprintf(" — %s", p.Description)
		}
		fmt.Fprintln(w, line)
	}
}
