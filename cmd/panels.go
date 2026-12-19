package cmd

import (
	"fmt"
	"sort"

	"github.com/codyconfer/pockit/internal/fetching"
	"github.com/codyconfer/pockit/internal/planning"
	"github.com/codyconfer/pockit/internal/skills"
	uiadapter "github.com/codyconfer/pockit/internal/ui"
)

// reportSummary is presentation-only: the JSON report contracts stay unchanged.
func reportSummary(report any) []string {
	switch r := report.(type) {
	case fetching.Report:
		return []string{fmt.Sprintf("Sources: %d successful · %d failed · %d skipped", r.Success, r.Failed, r.Skipped)}
	case skills.Report:
		lines := []string{fmt.Sprintf("Artifacts: %d · Written: %d · Unavailable mappings: %d", len(r.Artifacts), r.Written, r.Failed)}
		if r.DryRun {
			lines = append(lines, "Dry run: no files written.")
		}
		return lines
	case planning.Report:
		lines := []string{fmt.Sprintf("Unique sources: %d", len(r.Entries))}
		keys := make([]string, 0, len(r.Summary))
		for key := range r.Summary {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			lines = append(lines, fmt.Sprintf("%s: %d", key, r.Summary[key]))
		}
		return lines
	case map[string]any:
		if count, ok := r["unique_sources"].(int); ok {
			return []string{fmt.Sprintf("Catalog valid · Unique sources: %d", count)}
		}
	}
	return nil
}

func reportSections(report any) []uiadapter.ReportSection {
	sections := []uiadapter.ReportSection{{Title: "Overview", Lines: reportSummary(report)}}
	switch r := report.(type) {
	case map[string]any:
		if names, ok := r["skills"].([]string); ok {
			sections = append(sections, uiadapter.ReportSection{Title: "Skills", Lines: names})
		}
	case planning.Report:
		sections = append(sections, planSection(r))
	case fetching.Report:
		sections = append(sections, fetchSection(r))
	case skills.Report:
		sections = append(sections, generationSections(r)...)
	}
	return sections
}

func planSection(r planning.Report) uiadapter.ReportSection {
	sources := uiadapter.ReportSection{Title: "Sources"}
	for _, entry := range r.Entries {
		url := entry.URL
		if url == "" {
			url = "(no URL)"
		}
		sources.Lines = append(sources.Lines, fmt.Sprintf("%s · cache: %s", url, entry.CacheStatus))
		for _, mapping := range entry.Mappings {
			line := fmt.Sprintf("  %s: %s", mapping.Context.Skill, mapping.Action)
			if mapping.Output != "" {
				line += " → " + mapping.Output
			}
			sources.Lines = append(sources.Lines, line)
		}
	}
	return sources
}

func fetchSection(r fetching.Report) uiadapter.ReportSection {
	outcomes := uiadapter.ReportSection{Title: "Source outcomes"}
	for _, outcome := range r.Outcomes {
		lines := fmt.Sprintf("%s · %s", outcome.Outcome, outcome.URL)
		if outcome.Cached {
			lines += " (cached)"
		}
		outcomes.Lines = append(outcomes.Lines, lines)
		if outcome.Detail != "" {
			outcomes.Lines = append(outcomes.Lines, "  "+outcome.Detail)
		}
	}
	return outcomes
}

func generationSections(r skills.Report) []uiadapter.ReportSection {
	artifacts := uiadapter.ReportSection{Title: "Artifacts"}
	for _, artifact := range r.Artifacts {
		artifacts.Lines = append(artifacts.Lines, fmt.Sprintf("%s · %d bytes", artifact.Path, artifact.Bytes))
	}
	results := uiadapter.ReportSection{Title: "Mapping results"}
	for _, result := range r.Results {
		line := fmt.Sprintf("%s · %s / %s · %s", result.Status, result.Skill, result.Action, result.ID)
		results.Lines = append(results.Lines, line)
		if result.Detail != "" {
			results.Lines = append(results.Lines, "  "+result.Detail)
		}
	}
	return []uiadapter.ReportSection{artifacts, results}
}
