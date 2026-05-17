package projectanalysis

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

func buildProjectOverviewContext(dir string) (string, error) {
	var b strings.Builder

	// header
	fmt.Fprintf(&b, "=== PROJECT CONTEXT ===\n")
	fmt.Fprintf(&b, "Project: %s\n", filepath.Base(dir))
	fmt.Fprintf(&b, "Date: %s\n\n", time.Now().Format("Mon 02 Jan 2006 15:04:05"))

	// 1. module
	fmt.Fprintf(&b, "=== MODULE ===\n")
	gomod := filepath.Join(dir, "go.mod")
	if content, err := readFirstNLines(gomod, 20); err == nil {
		b.WriteString(content)
	} else {
		b.WriteString("No go.mod\n")
	}

	// 2. project description
	writeProjectDescription(&b, dir)

	// 3. structure (2 levels deep)
	fmt.Fprintf(&b, "\n=== STRUCTURE ===\n")
	b.WriteString(buildTree(dir, 2))

	// 4. types
	fmt.Fprintf(&b, "\n=== TYPES ===\n")
	types, err := grepGoFiles(dir, func(line, path string) bool {
		return strings.HasPrefix(line, "type ") &&
			!strings.Contains(path, "_test.go")
	}, func(path, line string) string {
		rel, _ := filepath.Rel(dir, path)
		return fmt.Sprintf("%s:%s", rel, line)
	}, 0)
	if err == nil {
		b.WriteString(strings.Join(types, "\n"))
		b.WriteString("\n")
	}

	// 5. functions
	fmt.Fprintf(&b, "\n=== FUNCTIONS ===\n")
	funcs, err := grepGoFiles(dir, func(line, path string) bool {
		return strings.HasPrefix(line, "func ") &&
			!strings.Contains(path, "_test.go")
	}, func(path, line string) string {
		rel, _ := filepath.Rel(dir, path)
		return fmt.Sprintf("%s:%s", rel, line)
	}, 60)
	if err == nil {
		b.WriteString(strings.Join(funcs, "\n"))
		b.WriteString("\n")
	}

	// 6. summary
	fmt.Fprintf(&b, "\n=== SUMMARY ===\n")
	goFiles, totalLOC := countGoFiles(dir)
	fmt.Fprintf(&b, "Go files: %d\n", goFiles)
	fmt.Fprintf(&b, "Total LOC: %d\n", totalLOC)

	return b.String(), nil
}

func writeProjectDescription(b *strings.Builder, dir string) {
	if readme := firstReadableFile(dir, []string{"README.md", "readme.md"}); readme != "" {
		fmt.Fprintf(b, "\n=== PROJECT DESCRIPTION ===\n")
		b.WriteString(readme)
	}
}

func firstReadableFile(dir string, names []string) string {
	for _, name := range names {
		content, err := readFirstNLines(filepath.Join(dir, name), 80)
		if err == nil && strings.TrimSpace(content) != "" {
			return content
		}
	}

	return ""
}
