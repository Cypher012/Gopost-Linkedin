package projectanalysis

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const defaultMaxFileBytes = 20_000

type ChangedFile struct {
	Path    string
	Source  string
	Added   int
	Deleted int
}

func CollectProjectFiles(projectPath string) ([]ChangedFile, string, error) {
	if projectPath == "" {
		projectPath = "."
	}

	status, err := gitOutput(projectPath, "status", "--short")
	if err != nil {
		return nil, "", err
	}

	files := []ChangedFile{}
	files = append(files, changedFilesWithNumstat(projectPath, "unstaged", "diff", "--numstat")...)
	files = append(files, changedFilesWithNumstat(projectPath, "staged", "diff", "--cached", "--numstat")...)

	if len(files) == 0 {
		for _, file := range changedFilesFromGit(projectPath, "untracked", "ls-files", "--others", "--exclude-standard") {
			file.Added = countFileLines(filepath.Join(projectPath, file.Path))
			files = append(files, file)
		}
	}

	files = filterChangedFiles(files)
	sortChangedFilesByLineCount(files)

	return files, status, nil
}

func changedFilesFromGit(projectPath, source string, args ...string) []ChangedFile {
	output, err := gitOutput(projectPath, args...)
	if err != nil {
		return nil
	}

	files := []ChangedFile{}
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		files = append(files, ChangedFile{
			Path:   line,
			Source: source,
		})
	}

	return files
}

func changedFilesWithNumstat(projectPath, source string, args ...string) []ChangedFile {
	output, err := gitOutput(projectPath, args...)
	if err != nil {
		return nil
	}

	files := []ChangedFile{}
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			continue
		}

		files = append(files, ChangedFile{
			Path:    parts[2],
			Source:  source,
			Added:   parseNumstatCount(parts[0]),
			Deleted: parseNumstatCount(parts[1]),
		})
	}

	return files
}

func parseNumstatCount(value string) int {
	count, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}

	return count
}

func gitOutput(projectPath string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = projectPath

	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return string(output), nil
}

func filterChangedFiles(files []ChangedFile) []ChangedFile {
	seen := map[string]bool{}
	filtered := []ChangedFile{}

	for _, file := range files {
		if seen[file.Path] || shouldSkipFile(file.Path) || shouldSkipDiffFile(file.Path) {
			continue
		}
		seen[file.Path] = true
		filtered = append(filtered, file)
	}

	return filtered
}

func shouldSkipFile(path string) bool {
	base := filepath.Base(path)
	ext := strings.ToLower(filepath.Ext(path))

	skippedFiles := map[string]bool{
		"go.sum":            true,
		"package-lock.json": true,
		"yarn.lock":         true,
		"pnpm-lock.yaml":    true,
	}
	if skippedFiles[base] {
		return true
	}

	for _, part := range strings.Split(filepath.ToSlash(path), "/") {
		if strings.HasPrefix(part, ".") {
			return true
		}
		switch part {
		case "node_modules", "vendor", "dist", "build", "coverage":
			return true
		}
	}

	skippedExts := map[string]bool{
		".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
		".pdf": true, ".zip": true, ".tar": true, ".gz": true,
		".exe": true, ".bin": true, ".sqlite": true, ".db": true,
	}

	return skippedExts[ext]
}

func sortChangedFilesByLineCount(files []ChangedFile) {
	sort.Slice(files, func(i, j int) bool {
		leftChanges := files[i].Added + files[i].Deleted
		rightChanges := files[j].Added + files[j].Deleted
		if leftChanges != rightChanges {
			return leftChanges > rightChanges
		}

		return files[i].Path < files[j].Path
	})
}

func readLimitedFile(path string, limit int64) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() || info.Size() > limit {
		return "", os.ErrInvalid
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func countFileLines(path string) int {
	content, err := readLimitedFile(path, defaultMaxFileBytes)
	if err != nil || content == "" {
		return 0
	}

	return strings.Count(content, "\n") + 1
}
