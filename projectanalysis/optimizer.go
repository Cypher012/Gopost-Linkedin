package projectanalysis

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type RepoContext struct {
	Files      []string
	EntryFiles []string
	StackHints []string
	Summary    string
}

type DetectCodeBaseResult struct {
	Language string
	Score    int
}

func RgFiles() ([]string, error) {
	cmd := exec.Command(
		"rg",
		"--files",
		"-g", "!node_modules",
		"-g", "!vendor",
		"-g", "!dist",
		"-g", "!build",
	)

	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}

func DetectCodebase(files []string) DetectCodeBaseResult {
	scores := map[string]int{}

	manifestWeights := map[string]struct {
		lang  string
		score int
	}{
		"go.mod":           {"Go", 100},
		"package.json":     {"TypeScript/JavaScript", 100},
		"tsconfig.json":    {"TypeScript", 80},
		"Cargo.toml":       {"Rust", 100},
		"pyproject.toml":   {"Python", 100},
		"requirements.txt": {"Python", 70},
		"pom.xml":          {"Java", 100},
		"build.gradle":     {"Java/Kotlin", 90},
		"composer.json":    {"PHP", 100},
		"Gemfile":          {"Ruby", 100},
	}

	extensionWeights := map[string]struct {
		lang  string
		score int
	}{
		".go":   {"Go", 3},
		".ts":   {"TypeScript", 3},
		".tsx":  {"TypeScript", 4},
		".js":   {"JavaScript", 2},
		".jsx":  {"JavaScript", 3},
		".py":   {"Python", 3},
		".rs":   {"Rust", 3},
		".java": {"Java", 3},
		".kt":   {"Kotlin", 3},
		".php":  {"PHP", 3},
		".rb":   {"Ruby", 3},
	}

	for _, file := range files {
		base := filepath.Base(file)

		// Strong manifest detection
		if manifest, ok := manifestWeights[base]; ok {
			scores[manifest.lang] += manifest.score
		}

		// Extension detection
		ext := strings.ToLower(filepath.Ext(file))

		if lang, ok := extensionWeights[ext]; ok {
			scores[lang.lang] += lang.score
		}
	}

	var bestLang string
	var bestScore int

	for lang, score := range scores {
		if score > bestScore {
			bestLang = lang
			bestScore = score
		}
	}

	return DetectCodeBaseResult{
		Language: bestLang,
		Score:    bestScore,
	}
}

// GetProjectContext returns a lightweight project summary for Claude.
// Currently supports Go projects only.
// TODO: add TypeScript, Rust, Python, Java support

// readFirstNLines reads first n lines of a file
func readFirstNLines(path string, n int) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for i := 0; i < n && scanner.Scan(); i++ {
		lines = append(lines, scanner.Text())
	}
	return strings.Join(lines, "\n") + "\n", nil
}

// grepGoFiles walks dir, reads each .go file line by line,
// calls match() per line, formats with format(), respects limit (0 = no limit)
func grepGoFiles(
	dir string,
	match func(line, path string) bool,
	format func(path, line string) string,
	limit int,
) ([]string, error) {
	var results []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if shouldSkipProjectDir(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := scanner.Text()
			if match(line, path) {
				results = append(results, format(path, line))
				if limit > 0 && len(results) >= limit {
					return fmt.Errorf("limit reached") // stop walking
				}
			}
		}
		return nil
	})

	// "limit reached" is not a real error
	if err != nil && err.Error() != "limit reached" {
		return results, err
	}

	return results, nil
}

// buildTree builds a directory tree up to maxDepth levels

// countGoFiles counts .go files and total lines
func countGoFiles(dir string) (fileCount, lineCount int) {
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if shouldSkipProjectDir(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) == ".go" && !strings.Contains(path, "_test.go") {
			fileCount++
			if content, err := os.ReadFile(path); err == nil {
				lineCount += strings.Count(string(content), "\n")
			}
		}
		return nil
	})
	return
}
