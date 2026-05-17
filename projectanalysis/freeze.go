package projectanalysis

import (
	"fmt"
	"linkedin-bot/state"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"sync"
)

func RenderScreenshots(projectPath string, candidates []state.ScreenshotCandidate, selected []state.SelectedScreenshot) ([]state.RenderedScreenshot, error) {
	byID := map[string]state.ScreenshotCandidate{}
	for _, candidate := range candidates {
		byID[candidate.ID] = candidate
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	outputDir := filepath.Join(home, ".gopost", "screenshots")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, err
	}

	type renderResult struct {
		screenshot state.RenderedScreenshot
		err        error
	}

	results := make(chan renderResult, len(selected))
	var wg sync.WaitGroup

	for _, item := range selected {
		candidate, ok := byID[item.CandidateID]
		if !ok {
			continue
		}

		wg.Add(1)
		go func(item state.SelectedScreenshot, candidate state.ScreenshotCandidate) {
			defer wg.Done()

			outputPath := filepath.Join(outputDir, fmt.Sprintf("%02d-%s.png", item.Priority, candidate.ID))

			err := runFreeze(projectPath, candidate, outputPath)
			if err != nil {
				results <- renderResult{err: err}
				return
			}

			results <- renderResult{
				screenshot: state.RenderedScreenshot{
					CandidateID: candidate.ID,
					File:        candidate.File,
					StartLine:   candidate.StartLine,
					EndLine:     candidate.EndLine,
					ImagePath:   outputPath,
					Caption:     item.Caption,
				},
			}
		}(item, candidate)
	}

	wg.Wait()
	close(results)

	rendered := []state.RenderedScreenshot{}
	for result := range results {
		if result.err != nil {
			return rendered, result.err
		}
		rendered = append(rendered, result.screenshot)
	}

	sort.Slice(rendered, func(i, j int) bool {
		return rendered[i].ImagePath < rendered[j].ImagePath
	})

	return rendered, nil
}

func runFreeze(projectPath string, candidate state.ScreenshotCandidate, outputPath string) error {
	lineRange := fmt.Sprintf("%d,%d", candidate.StartLine, candidate.EndLine)

	cmd := exec.Command(
		"freeze",
		candidate.File,
		"--lines", lineRange,
		"--language", candidate.Language,
		"--theme", "nord",
		"--padding", "40",
		"--margin", "20",
		"--border.radius", "12",
		"--shadow.blur", "25",
		"--shadow.x", "0",
		"--shadow.y", "8",
		"--background", "#1a1a2e",
		"--font.size", "14",
		"--line-height", "1.4",
		"--show-line-numbers",
		"--window",
		"-o", outputPath,
	)
	cmd.Dir = projectPath

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("freeze failed: %w: %s", err, string(output))
	}

	return nil
}
