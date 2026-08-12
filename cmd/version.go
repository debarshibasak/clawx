package cmd

import (
	"fmt"
	"runtime"
	"runtime/debug"

	"github.com/spf13/cobra"
)

// Build stamps, set at link time by the Makefile:
//
//	-ldflags "-X github.com/adaptive-scale/clawx/cmd.version=v1.2.3 ..."
//
// A plain "go build ." leaves them at their defaults, and versionString falls
// back to the module version the toolchain records for "go install" builds.
var (
	version = "dev"
	commit  = ""
	date    = ""
)

// versionString reports the release version, preferring the linker stamp and
// falling back to the module version embedded by "go install".
func versionString() string {
	if version != "" && version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return "dev"
}

// commitString reports the source revision, preferring the linker stamp and
// falling back to the VCS revision the toolchain stamps into the build info.
func commitString() string {
	if commit != "" {
		return commit
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			if len(s.Value) > 12 {
				return s.Value[:12]
			}
			return s.Value
		}
	}
	return ""
}

// buildDate reports the build timestamp, falling back to the VCS commit time.
func buildDate() string {
	if date != "" {
		return date
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.time" {
			return s.Value
		}
	}
	return ""
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the clawx version",
	Long: `Print the clawx version along with the commit it was built from, the build
timestamp, and the Go toolchain and platform it was built for.

Use --short to print just the version, which is convenient in scripts:

    clawx version --short`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		if short, _ := cmd.Flags().GetBool("short"); short {
			fmt.Fprintln(out, versionString())
			return nil
		}

		fmt.Fprintf(out, "clawx %s\n", versionString())
		if c := commitString(); c != "" {
			fmt.Fprintf(out, "commit:  %s\n", c)
		}
		if d := buildDate(); d != "" {
			fmt.Fprintf(out, "built:   %s\n", d)
		}
		fmt.Fprintf(out, "go:      %s\n", runtime.Version())
		fmt.Fprintf(out, "os/arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
		return nil
	},
}

func init() {
	versionCmd.Flags().Bool("short", false, "print only the version string")
}
