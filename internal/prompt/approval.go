package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

// ApprovalRequest holds all data shown to the user before install.
type ApprovalRequest struct {
	Package      *pkg.Package
	EnvStatus    map[string]bool   // key=var name, value=present
	DepStatus    map[string]bool   // key=dep name, value=installed
	Params       map[string]string // resolved parameter values
	RegistryURL  string
	ExpectedSHA  string
	ActualSHA    string
	AutoApprove  bool   // if true, skip interactive prompt and approve automatically
	ProviderName string // agent CLI that will execute the package (claude, codex, opencode, gemini, agy)
}

// Show renders the approval prompt to stderr and reads Y/n from stdin.
// Returns true if the user approved.
func Show(req ApprovalRequest) (bool, error) {
	w := os.Stderr

	fmt.Fprintln(w, "\n────────────────────────────────────────────────────")
	fmt.Fprintln(w, "  CLAWX INSTALL APPROVAL")
	fmt.Fprintln(w, "────────────────────────────────────────────────────")
	fmt.Fprintf(w, "\n  Package:     %s\n", req.Package.Meta.Name)
	if req.Package.Meta.Version != "" {
		fmt.Fprintf(w, "  Version:     %s\n", req.Package.Meta.Version)
	}
	if req.Package.Meta.Author != "" {
		author := req.Package.Meta.Author
		if req.Package.Meta.AuthorEmail != "" {
			author += " <" + req.Package.Meta.AuthorEmail + ">"
		}
		fmt.Fprintf(w, "  Author:      %s\n", author)
	}
	if req.Package.Meta.Description != "" {
		fmt.Fprintf(w, "  Description: %s\n", req.Package.Meta.Description)
	}
	if req.RegistryURL != "" {
		fmt.Fprintf(w, "  Source:      %s\n", req.Package.SourceURL)
	}

	// SHA verification status
	fmt.Fprintln(w, "\n  SHA256 Verification:")
	if req.ExpectedSHA == "" {
		fmt.Fprintf(w, "    [~~] %s  (no expected hash in registry — trust on first use)\n", req.ActualSHA)
	} else if req.ExpectedSHA == req.ActualSHA {
		fmt.Fprintf(w, "    [OK] %s\n", shortHash(req.ActualSHA))
	} else {
		fmt.Fprintf(w, "    [!!] MISMATCH — expected %s, got %s\n",
			shortHash(req.ExpectedSHA), shortHash(req.ActualSHA))
	}

	// Parameters
	if len(req.Package.Meta.Params) > 0 {
		fmt.Fprintln(w, "\n  Parameters:")
		for _, p := range req.Package.Meta.Params {
			val := req.Params[p.Name]
			marker := "[*]"
			if val == "" {
				if p.Required {
					marker = "[!!]"
				} else {
					marker = "[~~]"
				}
				val = "(not set)"
			}
			fmt.Fprintf(w, "    %s %-20s = %s\n", marker, p.Name, val)
		}
	}

	// Allowed tools
	if len(req.Package.Meta.AllowedTools) > 0 {
		fmt.Fprintln(w, "\n  Allowed Tools:")
		for _, t := range req.Package.Meta.AllowedTools {
			fmt.Fprintf(w, "    [*] %s\n", t)
		}
	} else {
		fmt.Fprintln(w, "\n  Allowed Tools:  (none — read-only mode)")
	}

	// Environment variables
	warnings := 0
	if len(req.EnvStatus) > 0 {
		fmt.Fprintln(w, "\n  Required Environment Variables:")
		for varName, present := range req.EnvStatus {
			if present {
				fmt.Fprintf(w, "    [OK] %-20s (set)\n", varName)
			} else {
				fmt.Fprintf(w, "    [!!] %-20s (NOT set)\n", varName)
				warnings++
			}
		}
	}

	// Dependencies
	if len(req.DepStatus) > 0 {
		fmt.Fprintln(w, "\n  Dependencies:")
		for dep, satisfied := range req.DepStatus {
			if satisfied {
				fmt.Fprintf(w, "    [OK] %s\n", dep)
			} else {
				fmt.Fprintf(w, "    [!!] %-20s (NOT installed — run: clawx run %s)\n", dep, dep)
				warnings++
			}
		}
	}

	if warnings > 0 {
		fmt.Fprintf(w, "\n  WARNING: %d check(s) not satisfied.\n", warnings)
	}

	providerName := req.ProviderName
	if providerName == "" {
		providerName = "claude"
	}
	fmt.Fprintf(w, "\n  This package will run under the %s CLI using the tools listed above.\n", providerName)
	fmt.Fprintf(w, "  Review them and approve when you're comfortable — you're in control of what runs.\n")

	defaultOK := warnings == 0

	if req.AutoApprove {
		fmt.Fprintln(w, "\n[--yes] auto-approved")
		return true, nil
	}

	var promptText string
	if defaultOK {
		promptText = "\nProceed with installation? [Y/n]: "
	} else {
		promptText = "\nProceed with installation? [y/N]: "
	}
	fmt.Fprint(w, promptText)
	_ = w.Sync()

	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	line = strings.TrimSpace(strings.ToLower(line))
	if line == "" {
		return defaultOK, nil
	}
	return line == "y" || line == "yes", nil
}

func shortHash(h string) string {
	if len(h) <= 16 {
		return h
	}
	return h[:16] + "..."
}
