package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RenderMarkdown formats a RunReport into a concise Markdown summary table plus top surviving mutants.
func RenderMarkdown(rep RunReport) string {
	var b strings.Builder
	b.WriteString("# Go AST Mutation Testing Report (`tools/muttest`)\n\n")
	fmt.Fprintf(&b, "- **Generated (UTC):** `%s`\n", rep.GeneratedAt)
	fmt.Fprintf(&b, "- **Mode:** `%s` (workers=`%d`, max-per-file=`%d`)\n", rep.Mode, rep.Workers, rep.MaxPerFile)
	fmt.Fprintf(&b, "- **Overall Score:** **%.1f%%** (Killed=%d, Timeout=%d, Survived=%d, CompileError=%d, Total=%d)\n\n",
		rep.MutationScore, rep.Killed, rep.Timeout, rep.Survived, rep.CompileError, rep.Total)

	b.WriteString("| Package | Total | Killed | Timeout | Survived | CompileError | Mutation Score |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|\n")
	for _, ps := range rep.Packages {
		fmt.Fprintf(&b, "| `%s` | %d | %d | %d | %d | %d | **%.1f%%** |\n",
			ps.Package, ps.Total, ps.Killed, ps.Timeout, ps.Survived, ps.CompileError, ps.MutationScore)
	}
	fmt.Fprintf(&b, "| **TOTAL** | **%d** | **%d** | **%d** | **%d** | **%d** | **%.1f%%** |\n",
		rep.Total, rep.Killed, rep.Timeout, rep.Survived, rep.CompileError, rep.MutationScore)

	if len(rep.Survivors) > 0 {
		b.WriteString("\n## Surviving Mutants (Sample / Improvement Targets)\n\n")
		b.WriteString("| Location | Operator | Mutation |\n")
		b.WriteString("|---|---|---|\n")
		limit := min(len(rep.Survivors), 40)
		for _, s := range rep.Survivors[:limit] {
			fmt.Fprintf(&b, "| `%s:%d` | `%s` | `%s` |\n", s.Site.File, s.Site.Line, s.Site.Operator, s.Site.Description)
		}
		if len(rep.Survivors) > limit {
			fmt.Fprintf(&b, "\n_Showing %d of %d surviving mutants._\n", limit, len(rep.Survivors))
		}
	}
	return b.String()
}

// WriteReports writes optional Markdown and JSON reports to disk.
func WriteReports(rep RunReport, mdPath, jsonPath string) error {
	if mdPath != "" {
		if err := os.MkdirAll(filepath.Dir(mdPath), 0o750); err != nil {
			return fmt.Errorf("mkdir report-md: %w", err)
		}
		if err := os.WriteFile(mdPath, []byte(RenderMarkdown(rep)), 0o600); err != nil {
			return fmt.Errorf("write report-md: %w", err)
		}
	}
	if jsonPath != "" {
		if err := os.MkdirAll(filepath.Dir(jsonPath), 0o750); err != nil {
			return fmt.Errorf("mkdir report-json: %w", err)
		}
		raw, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return fmt.Errorf("marshal report-json: %w", err)
		}
		if err := os.WriteFile(jsonPath, append(raw, '\n'), 0o600); err != nil {
			return fmt.Errorf("write report-json: %w", err)
		}
	}
	return nil
}
