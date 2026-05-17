package projectanalysis

import (
	"fmt"
	"linkedin-bot/state"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type lineRange struct {
	Start int
	End   int
}

func BuildScreenshotCandidates(projectPath string) ([]state.ScreenshotCandidate, error) {
	files, _, err := CollectProjectFiles(projectPath)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		files = representativeProjectFiles(projectPath, 10)
	}

	candidates := make([]state.ScreenshotCandidate, 0, len(files))

	for _, file := range files {
		ranges := changedLineRanges(projectPath, file.Path)
		source := "changed_hunk"
		if len(ranges) == 0 {
			source = "code_block_fallback"
			if file.Source == "representative" {
				source = "representative"
			}
			ranges = []lineRange{fallbackLineRange(projectPath, file.Path)}
		}

		for _, lineRange := range ranges {
			lineRange = clampLineRange(projectPath, file.Path, lineRange)
			if lineRange.End < lineRange.Start {
				continue
			}

			candidate := state.ScreenshotCandidate{
				ID:        fmt.Sprintf("candidate_%d", len(candidates)+1),
				File:      file.Path,
				StartLine: lineRange.Start,
				EndLine:   lineRange.End,
				Language:  languageFromFile(file.Path),
				Source:    source,
				Summary:   screenshotSummary(file.Path, source, lineRange),
				Snippet:   snippetForRange(projectPath, file.Path, lineRange),
			}
			candidates = append(candidates, candidate)

			if len(candidates) >= 10 {
				return candidates, nil
			}
		}
	}

	return candidates, nil
}

func representativeProjectFiles(projectPath string, limit int) []ChangedFile {
	files := []ChangedFile{}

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

		rel, err := filepath.Rel(projectPath, path)
		if err != nil || shouldSkipFile(rel) || shouldSkipDiffFile(rel) || languageFromFile(rel) == "" {
			return nil
		}

		files = append(files, ChangedFile{
			Path:   filepath.ToSlash(rel),
			Source: "representative",
			Added:  projectFilePriority(projectPath, rel),
		})

		return nil
	})

	sortChangedFilesByLineCount(files)
	if len(files) > limit {
		return files[:limit]
	}

	return files
}

func projectFilePriority(projectPath, path string) int {
	base := strings.ToLower(filepath.Base(path))
	cleanPath := filepath.ToSlash(path)

	score := countFileLines(filepath.Join(projectPath, path))
	switch base {
	case "main.go", "app.go", "index.ts", "index.tsx", "index.js", "index.jsx", "main.py", "main.rs":
		score += 1000
	}

	score += countCodeSignals(filepath.Join(projectPath, path)) * 40

	depth := strings.Count(cleanPath, "/")
	if depth <= 1 {
		score += 120
	} else {
		score -= depth * 15
	}

	return score
}

func countCodeSignals(path string) int {
	content, err := readLimitedFile(path, defaultMaxFileBytes)
	if err != nil {
		return 0
	}

	signals := 0
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if isInterestingCodeStart(trimmed) ||
			strings.HasPrefix(trimmed, "class ") ||
			strings.HasPrefix(trimmed, "export ") ||
			strings.HasPrefix(trimmed, "def ") ||
			strings.HasPrefix(trimmed, "impl ") {
			signals++
		}
	}

	return signals
}

func screenshotSummary(filePath, source string, item lineRange) string {
	switch source {
	case "changed_hunk":
		return fmt.Sprintf("%s changed around lines %d-%d", filePath, item.Start, item.End)
	default:
		return fmt.Sprintf("%s representative code around lines %d-%d", filePath, item.Start, item.End)
	}
}

func changedLineRanges(projectPath, filePath string) []lineRange {
	output, err := gitOutput(projectPath, "diff", "--unified=0", "--", filePath)
	if err != nil || strings.TrimSpace(output) == "" {
		output, err = gitOutput(projectPath, "diff", "--cached", "--unified=0", "--", filePath)
	}
	if err != nil || strings.TrimSpace(output) == "" {
		return nil
	}

	ranges := []lineRange{}
	for _, line := range strings.Split(output, "\n") {
		if !strings.HasPrefix(line, "@@") {
			continue
		}

		start, count, ok := parseNewHunkRange(line)
		if !ok {
			continue
		}

		end := start
		if count > 0 {
			end = start + count - 1
		}

		ranges = append(ranges, expandLineRange(start, end))
	}

	return mergeLineRanges(ranges)
}

func parseNewHunkRange(header string) (int, int, bool) {
	parts := strings.Split(header, " ")
	if len(parts) < 3 {
		return 0, 0, false
	}

	newPart := strings.TrimPrefix(parts[2], "+")
	pieces := strings.SplitN(newPart, ",", 2)

	start, err := strconv.Atoi(pieces[0])
	if err != nil {
		return 0, 0, false
	}

	count := 1
	if len(pieces) == 2 {
		count, err = strconv.Atoi(pieces[1])
		if err != nil {
			return 0, 0, false
		}
	}

	return start, count, true
}

func expandLineRange(start, end int) lineRange {
	expandedStart := start - 12
	if expandedStart < 1 {
		expandedStart = 1
	}

	return lineRange{
		Start: expandedStart,
		End:   end + 35,
	}
}

func mergeLineRanges(ranges []lineRange) []lineRange {
	if len(ranges) <= 1 {
		return ranges
	}

	merged := []lineRange{ranges[0]}
	for _, current := range ranges[1:] {
		last := &merged[len(merged)-1]
		if current.Start <= last.End+5 {
			if current.End > last.End {
				last.End = current.End
			}
			continue
		}
		merged = append(merged, current)
	}

	return merged
}

func fallbackLineRange(projectPath, filePath string) lineRange {
	lines, ok := readFileLines(projectPath, filePath)
	if !ok || len(lines) == 0 {
		return lineRange{Start: 1, End: 40}
	}

	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if isInterestingCodeStart(trimmed) {
			return lineRangeAround(index+1, len(lines))
		}
	}

	for index, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		return lineRangeAround(index+1, len(lines))
	}

	return lineRange{Start: 1, End: 1}
}

func isInterestingCodeStart(line string) bool {
	return strings.HasPrefix(line, "func ") ||
		strings.HasPrefix(line, "type ") ||
		strings.HasPrefix(line, "const ") ||
		strings.HasPrefix(line, "var ")
}

func lineRangeAround(lineNumber, totalLines int) lineRange {
	start := lineNumber - 8
	if start < 1 {
		start = 1
	}

	end := lineNumber + 55
	if end > totalLines {
		end = totalLines
	}

	return lineRange{Start: start, End: end}
}

func clampLineRange(projectPath, filePath string, item lineRange) lineRange {
	lines, ok := readFileLines(projectPath, filePath)
	if !ok || len(lines) == 0 {
		return item
	}

	if item.Start < 1 {
		item.Start = 1
	}
	if item.End > len(lines) {
		item.End = len(lines)
	}

	return item
}

func readFileLines(projectPath, filePath string) ([]string, bool) {
	content, err := os.ReadFile(filepath.Join(projectPath, filePath))
	if err != nil {
		return nil, false
	}

	return strings.Split(string(content), "\n"), true
}

func snippetForRange(projectPath, filePath string, item lineRange) string {
	lines, ok := readFileLines(projectPath, filePath)
	if !ok || len(lines) == 0 {
		return ""
	}

	item = clampLineRange(projectPath, filePath, item)
	if item.Start < 1 || item.End < item.Start {
		return ""
	}

	selected := lines[item.Start-1 : item.End]
	return strings.Join(selected, "\n")
}

func languageFromFile(path string) string {
	switch filepath.Ext(path) {
	case ".go":
		return "go"
	case ".ts", ".tsx":
		return "typescript"
	case ".js", ".jsx":
		return "javascript"
	case ".py":
		return "python"
	default:
		return ""
	}
}
