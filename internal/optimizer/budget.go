package optimizer

import (
	"fmt"
	"strings"

	"github.com/pchaher03/tokky/internal/parser"
)

// Result holds the selected files and token accounting for a budget run.
type Result struct {
	RawTokens       int
	OptimizedTokens int
	KeptFiles       []parser.FileEntry
	DroppedFiles    []parser.FileEntry
	DirectoryTree   string
	Rendered        string
}

func estimateTokens(text string) int {
	if len(text) == 0 {
		return 0
	}
	return (len(text) + 3) / 4
}

// Pack selects files in snapshot order up to maxTokens (when maxTokens > 0).
// If maxTokens <= 0, all files are included without a budget cap.
func Pack(snap *parser.Snapshot, maxTokens int) Result {
	rawTokens := 0
	for _, f := range snap.Files {
		rawTokens += f.Tokens
	}

	treeTokens := estimateTokens(snap.DirectoryTree)
	wrapperOverhead := 40 // framing tags/headers around tree and files

	var kept []parser.FileEntry
	var dropped []parser.FileEntry
	usedTokens := treeTokens + wrapperOverhead

	for _, f := range snap.Files {
		if maxTokens > 0 && len(kept) > 0 && usedTokens+f.Tokens > maxTokens {
			dropped = append(dropped, f)
			continue
		}
		if maxTokens > 0 && len(kept) == 0 && usedTokens+f.Tokens > maxTokens {
			// Even the first file exceeds the remaining budget; drop it cleanly.
			dropped = append(dropped, f)
			continue
		}
		kept = append(kept, f)
		usedTokens += f.Tokens
	}

	rendered := renderSnapshot(snap.DirectoryTree, kept)
	optTokens := estimateTokens(rendered)
	if optTokens == 0 && len(kept) > 0 {
		optTokens = usedTokens
	}

	return Result{
		RawTokens:       rawTokens,
		OptimizedTokens: optTokens,
		KeptFiles:       kept,
		DroppedFiles:    dropped,
		DirectoryTree:   snap.DirectoryTree,
		Rendered:        rendered,
	}
}

func renderSnapshot(tree string, files []parser.FileEntry) string {
	var b strings.Builder
	b.WriteString("<optimized_context>\n")
	if strings.TrimSpace(tree) != "" {
		b.WriteString("  <directory_tree>\n")
		b.WriteString(tree)
		b.WriteString("\n  </directory_tree>\n")
	}
	b.WriteString("  <files>\n")
	for _, f := range files {
		fmt.Fprintf(&b, "    <file path=%q language=%q tokens=%d>\n", f.Path, f.Language, f.Tokens)
		b.WriteString("<![CDATA[\n")
		b.WriteString(strings.ReplaceAll(f.Content, "]]>", "]]]]><![CDATA[>"))
		b.WriteString("\n]]>\n")
		b.WriteString("    </file>\n")
	}
	b.WriteString("  </files>\n")
	b.WriteString("</optimized_context>\n")
	return b.String()
}
