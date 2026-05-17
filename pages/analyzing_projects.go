package pages

import (
	"fmt"
	"linkedin-bot/projectanalysis"
	"linkedin-bot/state"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var analyzingProjectOutput *tview.TextView
var analyzingProjectHeader *tview.TextView
var analyzingProjectRunID int64

func SetAnalyzingProject(app *tview.Application, appState *state.AppState) {
	if analyzingProjectOutput == nil {
		return
	}

	if analyzingProjectHeader != nil {
		analyzingProjectHeader.SetText(headerText(currentAnalyzingTitle(appState)))
	}
	runID := atomic.AddInt64(&analyzingProjectRunID, 1)
	analyzingProjectOutput.SetText("")
	startAnalyzingProject(app, appState, runID)
}

func BuildAnalyzingProjectScreen(pages *tview.Pages, appState *state.AppState) tview.Primitive {
	output := buildAnalyzingProjectOutput()
	action := buildAnalyzingProjectAction()
	card := buildAnalyzingProjectCard(appState, output, action)

	layout := centeredPage(card)
	layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'b' {
			pages.SwitchToPage("select-project")
			return nil
		}
		if event.Key() == tcell.KeyEnter {
			pages.SwitchToPage("generating")
			return nil
		}
		return event
	})

	return layout
}

func buildAnalyzingProjectOutput() *tview.TextView {
	analyzingProjectOutput = tview.NewTextView().
		SetText("").
		SetTextColor(bodyColor)

	return analyzingProjectOutput
}

func startAnalyzingProject(app *tview.Application, appState *state.AppState, runID int64) {
	go func() {
		projectPath := appState.SelectedProject
		lines := []string{}
		appendLine := func(line string) {
			if atomic.LoadInt64(&analyzingProjectRunID) != runID {
				return
			}
			lines = append(lines, line)
			app.QueueUpdateDraw(func() {
				if atomic.LoadInt64(&analyzingProjectRunID) != runID {
					return
				}
				analyzingProjectOutput.SetText(strings.Join(lines, "\n"))
			})
			time.Sleep(150 * time.Millisecond)
		}

		appendLine("⠸ reading project...")
		appendLine("  " + displayPath(projectPath))
		appendLine("")

		if !isGitRepository(projectPath) {
			appendLine("✕ no git repository detected")
			appendLine("")
			appendLine("Press b to choose another project.")
			return
		}

		appendLine("✓ git repository detected")
		stats := projectanalysis.CollectProjectStats(projectPath)
		appendLine("✓ language: " + formatProjectStats(stats))
		appendLine("")

		files, _, err := projectanalysis.CollectProjectFiles(projectPath)
		if err != nil {
			appendLine("✕ could not read git changes")
			appendLine("  " + err.Error())
			return
		}
		if len(files) == 0 {
			appendLine("✓ no uncommitted changes found")
			appendLine("")
			appendLine("Press b to choose another project.")
			return
		}

		appendLine("✓ uncommitted changes found")
		appendLine("")
		setAnalyzedFiles(appState, files)
		appendLine("changed files:")
		for _, file := range firstChangedFiles(files, 5) {
			appendLine("  " + formatChangedFile(file))
		}
		if remaining := len(files) - 5; remaining > 0 {
			appendLine(fmt.Sprintf("  +%d more changed files", remaining))
		}
	}()
}

func setAnalyzedFiles(appState *state.AppState, files []projectanalysis.ChangedFile) {
	appState.AnalysisFiles = []state.AnalysisFile{}
	for index, file := range files {
		appState.AnalysisFiles = append(appState.AnalysisFiles, state.AnalysisFile{
			Path:     file.Path,
			Source:   file.Source,
			Added:    file.Added,
			Deleted:  file.Deleted,
			Selected: index < 5,
		})
	}
}

func firstChangedFiles(files []projectanalysis.ChangedFile, limit int) []projectanalysis.ChangedFile {
	if len(files) <= limit {
		return files
	}

	return files[:limit]
}

func displayPath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" || path == "" {
		return path
	}
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+"/") {
		return "~" + strings.TrimPrefix(path, home)
	}

	return path
}

func buildAnalyzingProjectAction() *tview.TextView {
	return tview.NewTextView().
		SetText(" enter continue   b back ").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)
}

func buildAnalyzingProjectCard(appState *state.AppState, output, action tview.Primitive) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 4, 0, false).
		AddItem(buildAnalyzingProjectHeader(currentAnalyzingTitle(appState)), 5, 0, false).
		AddItem(nil, 2, 0, false).
		AddItem(output, 16, 0, false).
		AddItem(nil, 2, 0, false).
		AddItem(action, 1, 0, false).
		AddItem(nil, 1, 0, false)
}

func currentAnalyzingTitle(appState *state.AppState) string {
	if appState.SelectedSeries != nil && appState.SelectedSeries.Name != "" {
		return appState.SelectedSeries.Name
	}

	return "analyzing project"
}

func buildAnalyzingProjectHeader(title string) *tview.Flex {
	analyzingProjectHeader = tview.NewTextView().
		SetText(headerText(title)).
		SetTextAlign(tview.AlignCenter).
		SetTextColor(brandColor)

	headerBox := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 1, 0, false).
		AddItem(analyzingProjectHeader, 1, 0, false).
		AddItem(nil, 1, 0, false)
	headerBox.SetBorder(true).
		SetBorderColor(brandColor).
		SetBorderPadding(0, 0, 2, 2)

	return headerBox
}

func headerText(title string) string {
	return diamond + "  gopost  ›  " + title
}

func formatProjectStats(stats projectanalysis.ProjectStats) string {
	if stats.Language == "" {
		stats.Language = "Unknown"
	}

	return fmt.Sprintf(
		"%s  (%s files · %s lines)",
		stats.Language,
		formatNumber(stats.FileCount),
		formatNumber(stats.LineCount),
	)
}

func formatChangedFile(file projectanalysis.ChangedFile) string {
	return fmt.Sprintf("%-28s %s", file.Path, formatLineChange(file))
}

func formatLineChange(file projectanalysis.ChangedFile) string {
	changes := []string{}
	if file.Added > 0 {
		changes = append(changes, "+"+formatNumber(file.Added))
	}
	if file.Deleted > 0 {
		changes = append(changes, "-"+formatNumber(file.Deleted))
	}
	if len(changes) == 0 {
		return "changed"
	}

	label := "lines"
	if len(changes) == 1 {
		value := strings.TrimPrefix(strings.TrimPrefix(changes[0], "+"), "-")
		if value == "1" {
			label = "line"
		}
	}

	return strings.Join(changes, " ") + " " + label
}

func formatNumber(value int) string {
	sign := ""
	if value < 0 {
		sign = "-"
		value = -value
	}

	text := strconv.Itoa(value)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}

	return sign + text
}
