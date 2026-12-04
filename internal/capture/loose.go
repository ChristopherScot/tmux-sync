package capture

import (
	"context"
	"io"

	"github.com/christopherscot/tmux-sync/internal/driver"
)

// BundleLooseFiles copies any non-repo directories under /workspace on the
// remote into outDir/loose/, so they ride along in the same tar stream the
// transfer step ships. These are the entries BundleRepos counted but didn't
// bundle (no .git, not in a git worktree).
//
// Conservative scope by design: only direct children of /workspace are
// copied (no /workspace itself, no `lost+found`, no dot-entries). The
// serial-handoff model means plain `cp -a` is enough — no merge needed.
//
// At restore time, the laptop side mirrors the loose tree back into
// workspaceRoot via reconstruct.RestoreLooseFiles.
func BundleLooseFiles(ctx context.Context, d driver.Driver, workspaceRoot, outDir string, stderr io.Writer) error {
	return looseWalk.run(ctx, d, workspaceRoot, outDir, stderr)
}

var looseWalk = workspaceWalk{
	caller: "BundleLooseFiles",
	subdir: "loose",
	prologue: `
count=0
`,
	body: `    if [ -d "$entry/.git" ] || (cd "$entry" && git rev-parse --git-dir >/dev/null 2>&1); then
        continue   # repo — handled by BundleRepos
    fi
    cp -a "$entry" "$out/loose/"
    count=$((count + 1))
`,
	epilogue: `
bytes=0
if [ "$count" -gt 0 ]; then
    # du -sb is GNU; fall back to wc-on-tar if -b is unsupported.
    bytes=$(du -sb "$out/loose" 2>/dev/null | cut -f1)
    [ -n "$bytes" ] || bytes='?'
fi
printf 'loose-files: %s entries, %s bytes copied\n' "$count" "$bytes" >&2
`,
}
