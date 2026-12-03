package main

import (
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/pchaher03/tokky/internal/optimizer"
	"github.com/pchaher03/tokky/internal/parser"
	"github.com/spf13/cobra"
)

var version = "0.1.0-dev"

func openInput(path string) (io.ReadCloser, error) {
	if path == "-" {
		return io.NopCloser(os.Stdin), nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open snapshot %q: %w", path, err)
	}
	return f, nil
}

func runOptimize(inputPath, outputPath string, maxTokens int) error {
	rc, err := openInput(inputPath)
	if err != nil {
		return err
	}
	defer rc.Close()

	snap, err := parser.Parse(rc)
	if err != nil {
		return err
	}

	res := optimizer.Pack(snap, maxTokens)

	if outputPath != "" {
		if err := os.WriteFile(outputPath, []byte(res.Rendered), 0o644); err != nil {
			return fmt.Errorf("write output %q: %w", outputPath, err)
		}
	} else {
		if _, err := fmt.Fprint(os.Stdout, res.Rendered); err != nil {
			return fmt.Errorf("write stdout: %w", err)
		}
	}

	savedPct := 0.0
	if res.RawTokens > 0 && res.OptimizedTokens < res.RawTokens {
		savedPct = float64(res.RawTokens-res.OptimizedTokens) / float64(res.RawTokens) * 100
	}

	fmt.Fprintf(
		os.Stderr,
		"tokky: %d -> %d tokens (%.1f%% saved) | kept=%d dropped=%d\n",
		res.RawTokens,
		res.OptimizedTokens,
		savedPct,
		len(res.KeptFiles),
		len(res.DroppedFiles),
	)
	return nil
}

func runStats(inputPath string, topN int) error {
	rc, err := openInput(inputPath)
	if err != nil {
		return err
	}
	defer rc.Close()

	snap, err := parser.Parse(rc)
	if err != nil {
		return err
	}

	totalTokens := 0
	langTokens := make(map[string]int)
	langFiles := make(map[string]int)

	files := make([]parser.FileEntry, len(snap.Files))
	copy(files, snap.Files)

	for _, f := range files {
		totalTokens += f.Tokens
		lang := f.Language
		if lang == "" {
			lang = "(unknown)"
		}
		langTokens[lang] += f.Tokens
		langFiles[lang]++
	}

	sort.Slice(files, func(i, j int) bool {
		if files[i].Tokens == files[j].Tokens {
			return files[i].Path < files[j].Path
		}
		return files[i].Tokens > files[j].Tokens
	})

	fmt.Printf("Snapshot:     %s\n", inputPath)
	fmt.Printf("Total files:  %d\n", len(files))
	fmt.Printf("Total tokens: %d\n", totalTokens)

	if len(langTokens) > 0 {
		type langStat struct {
			name   string
			tokens int
			files  int
		}
		langs := make([]langStat, 0, len(langTokens))
		for name, tok := range langTokens {
			langs = append(langs, langStat{name: name, tokens: tok, files: langFiles[name]})
		}
		sort.Slice(langs, func(i, j int) bool {
			return langs[i].tokens > langs[j].tokens
		})

		fmt.Println("\nBy language:")
		for _, l := range langs {
			pct := 0.0
			if totalTokens > 0 {
				pct = float64(l.tokens) / float64(totalTokens) * 100
			}
			fmt.Printf("  %-14s %8d tokens (%5.1f%%) across %d files\n", l.name, l.tokens, pct, l.files)
		}
	}

	if len(files) > 0 {
		limit := topN
		if len(files) < limit {
			limit = len(files)
		}
		fmt.Printf("\nTop %d files by token count:\n", limit)
		for i := 0; i < limit; i++ {
			pct := 0.0
			if totalTokens > 0 {
				pct = float64(files[i].Tokens) / float64(totalTokens) * 100
			}
			fmt.Printf("  %2d. %-45s %8d tokens (%5.1f%%)\n", i+1, files[i].Path, files[i].Tokens, pct)
		}
	}

	return nil
}

func main() {
	var (
		topN      int
		maxTokens int
		outFile   string
	)

	rootCmd := &cobra.Command{
		Use:     "tokky [path]",
		Short:   "Token-aware context optimizer for repository XML snapshots",
		Version: version,
		RunE: func(cmd *cobra.Command, args []string) error {
			input := ".context/live-context.xml"
			if len(args) > 0 {
				input = args[0]
			}
			return runOptimize(input, outFile, maxTokens)
		},
	}
	rootCmd.Flags().IntVar(&maxTokens, "max-tokens", 0, "Maximum token budget (0 = unlimited)")
	rootCmd.Flags().StringVarP(&outFile, "output", "o", "", "Write optimized output to file instead of stdout")

	statsCmd := &cobra.Command{
		Use:   "stats [path]",
		Short: "Show token statistics for a context snapshot",
		RunE: func(cmd *cobra.Command, args []string) error {
			input := ".context/live-context.xml"
			if len(args) > 0 {
				input = args[0]
			}
			return runStats(input, topN)
		},
	}
	statsCmd.Flags().IntVar(&topN, "top", 10, "Number of largest files to display")

	rootCmd.AddCommand(statsCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
