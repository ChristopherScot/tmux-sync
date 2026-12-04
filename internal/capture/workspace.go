package capture

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/christopherscot/tmux-sync/internal/driver"
)

// workspaceWalk is the shape shared by the capture steps that iterate the
// direct children of the workspace root on the remote: same argument
// checks, same script preamble, same entry loop (skipping non-directories,
// `lost+found` and dot-entries), same streaming of the script to a remote
// sh. Each step supplies only the parts that differ.
type workspaceWalk struct {
	// caller names the exported entry point in argument errors.
	caller string
	// subdir, under outDir, is created before the loop runs.
	subdir string
	// prologue runs before the loop, body once per entry (as "$entry",
	// with "$name" its basename), epilogue after it.
	prologue string
	body     string
	epilogue string
}

func (w workspaceWalk) run(ctx context.Context, d driver.Driver, workspaceRoot, outDir string, stderr io.Writer) error {
	if workspaceRoot == "" {
		return fmt.Errorf("%s: workspaceRoot is required", w.caller)
	}
	if outDir == "" {
		return fmt.Errorf("%s: outDir is required", w.caller)
	}
	script := w.script(workspaceRoot, outDir)
	return d.Exec(ctx, []string{"sh"}, strings.NewReader(script), io.Discard, stderr)
}

func (w workspaceWalk) script(workspaceRoot, outDir string) string {
	return "set -u\nout=" + shQuote(outDir) +
		"\nworkspace=" + shQuote(workspaceRoot) +
		"\nmkdir -p \"$out/" + w.subdir + "\"\n" + w.prologue +
		`for entry in "$workspace"/*/; do
    [ -d "$entry" ] || continue
    entry=${entry%/}
    name=$(basename "$entry")
    case "$name" in lost+found|.*) continue ;; esac
` + w.body + "done\n" + w.epilogue
}

// shQuote renders s as a single-quoted sh word, ending and reopening the
// quoting around any literal single quote.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, `'`, `'\''`) + "'"
}
