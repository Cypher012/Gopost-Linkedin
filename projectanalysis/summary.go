package projectanalysis

import (
	"os"
	"path/filepath"
	"strings"
)

type ProjectStats struct {
	Language  string
	FileCount int
	LineCount int
}

func CollectProjectStats(projectPath string) ProjectStats {
	byLanguage := map[string]ProjectStats{}

	_ = filepath.WalkDir(projectPath, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if shouldSkipProjectDir(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		language := languageFromPath(path)
		if language == "" {
			return nil
		}

		stats := byLanguage[language]
		stats.Language = language
		stats.FileCount++
		stats.LineCount += countFileLines(path)
		byLanguage[language] = stats
		return nil
	})

	best := ProjectStats{Language: "Unknown"}
	for _, stats := range byLanguage {
		if stats.FileCount > best.FileCount || stats.LineCount > best.LineCount {
			best = stats
		}
	}

	return best
}

func languageFromPath(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go":
		if strings.HasSuffix(path, "_test.go") {
			return ""
		}
		return "Go"
	case ".ts", ".tsx":
		return "TypeScript"
	case ".js", ".jsx":
		return "JavaScript"
	case ".py":
		return "Python"
	case ".rs":
		return "Rust"
	case ".java":
		return "Java"
	case ".kt":
		return "Kotlin"
	case ".php":
		return "PHP"
	case ".rb":
		return "Ruby"
	default:
		return ""
	}
}
