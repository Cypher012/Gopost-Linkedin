package projectanalysis

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

func GetProjectContext(dir string) (string, error) {
	return buildProjectOverviewContext(dir)
}

func GetChangedProjectContext(dir string) string {
	var b strings.Builder
	stats := CollectProjectStats(dir)

	fmt.Fprintf(&b, "=== PROJECT SNAPSHOT ===\n")
	fmt.Fprintf(&b, "Project: %s\n", filepath.Base(dir))
	fmt.Fprintf(&b, "Date: %s\n", time.Now().Format("Mon 02 Jan 2006 15:04:05"))
	fmt.Fprintf(&b, "Language: %s\n", stats.Language)
	fmt.Fprintf(&b, "Size: %d files, %d lines\n\n", stats.FileCount, stats.LineCount)

	fmt.Fprintf(&b, "=== MODULE ===\n")
	gomod := filepath.Join(dir, "go.mod")
	if content, err := readFirstNLines(gomod, 20); err == nil {
		b.WriteString(content)
	} else {
		b.WriteString("No go.mod\n")
	}

	writeProjectDescription(&b, dir)

	fmt.Fprintf(&b, "\n=== STRUCTURE ===\n")
	b.WriteString(buildTree(dir, 2))

	files, _, err := CollectProjectFiles(dir)
	if err == nil && len(files) > 0 {
		fmt.Fprintf(&b, "\n=== CHANGED FILES ===\n")
		for _, file := range files {
			fmt.Fprintf(&b, "%s  +%d -%d\n", file.Path, file.Added, file.Deleted)
		}

		fmt.Fprintf(&b, "\n=== CHANGE SUMMARY ===\n")
		fmt.Fprintf(&b, "%d source files changed\n", len(files))
		for _, file := range files {
			fmt.Fprintf(&b, "- %s changed by %d lines\n", file.Path, file.Added+file.Deleted)
		}
	}

	diff := filteredDiff(dir)
	if diff != "" && diff != "no changes\n" {
		fmt.Fprintf(&b, "\n=== RELEVANT DIFF ===\n")
		b.WriteString(diff)
	}

	return b.String()
}

func HasProjectChanges(dir string) bool {
	diff := strings.TrimSpace(filteredDiff(dir))
	return diff != "" && diff != "no changes"
}
