package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// banner is the clawx wordmark, shown above the root help output. The claw
// scratches on the last line double as the underline for the tagline.
const banner = `
  ██████╗██╗      █████╗ ██╗    ██╗██╗  ██╗
 ██╔════╝██║     ██╔══██╗██║    ██║╚██╗██╔╝
 ██║     ██║     ███████║██║ █╗ ██║ ╚███╔╝
 ██║     ██║     ██╔══██║██║███╗██║ ██╔██╗
 ╚██████╗███████╗██║  ██║╚███╔███╔╝██╔╝ ██╗
  ╚═════╝╚══════╝╚═╝  ╚═╝ ╚══╝╚══╝ ╚═╝  ╚═╝
   ╱╱╱  agent-driven package manager
`

// writeBanner prints the wordmark to w. It is decoration only, so it is
// skipped when the destination is not a terminal — `clawx help | grep ...`
// and CI logs stay clean, the same rule the progress spinner follows.
func writeBanner(w io.Writer) {
	if f, ok := w.(*os.File); !ok || !isTerminal(f) {
		return
	}
	fmt.Fprintln(w, strings.TrimPrefix(banner, "\n"))
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
