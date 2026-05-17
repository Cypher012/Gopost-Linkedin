package projectanalysis

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func buildTree(root string, maxDepth int) string {
	var b strings.Builder
	b.WriteString(".\n")

	var walk func(dir string, prefix string, depth int)
	walk = func(dir string, prefix string, depth int) {
		if depth > maxDepth {
			return
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}

		visibleEntries := []os.DirEntry{}
		for _, entry := range entries {
			if shouldSkipProjectDir(entry.Name()) {
				continue
			}
			visibleEntries = append(visibleEntries, entry)
		}

		for i, entry := range visibleEntries {
			connector := "├── "
			newPrefix := prefix + "│   "
			if i == len(visibleEntries)-1 {
				connector = "└── "
				newPrefix = prefix + "    "
			}

			fmt.Fprintf(&b, "%s%s%s\n", prefix, connector, entry.Name())

			if entry.IsDir() {
				walk(filepath.Join(dir, entry.Name()), newPrefix, depth+1)
			}
		}
	}

	walk(root, "", 0)
	return b.String()
}

func shouldSkipProjectDir(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}

	switch name {
	case "vendor", "node_modules", "dist", "build", "tmp", "coverage":
		return true
	default:
		return false
	}
}
