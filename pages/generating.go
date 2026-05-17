package pages

import (
	"fmt"
	"linkedin-bot/ai"
	"linkedin-bot/config"
	"linkedin-bot/projectanalysis"
	"linkedin-bot/state"
	"strings"
	"sync/atomic"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var generatingOutput *tview.TextView
var generatingScreenshots *tview.TextView
var generatingStatus *tview.TextView
var generatingMeta *tview.TextView
var generatingRunID int64

func SetGenerating(app *tview.Application, env *config.Env, appState *state.AppState) {
	if generatingOutput == nil {
		return
	}

	runID := atomic.AddInt64(&generatingRunID, 1)
	setGeneratingLoading(appState, true, true)
	generatePostAndScreenshots(app, appState, env, runID)
}

func BuildGeneratingScreen(app *tview.Application, pages *tview.Pages, env *config.Env, appState *state.AppState) tview.Primitive {

	generatingStatus = tview.NewTextView().
		SetText("⠸ generating post with Claude").
		SetTextColor(accentColor)

	generatingMeta = tview.NewTextView().
		SetText(generatingMetaText(appState)).
		SetTextColor(mutedColor)

	generatingOutput = tview.NewTextView().
		SetText("Waiting for draft...").
		SetTextColor(bodyColor).
		SetWrap(true).
		SetDynamicColors(true)
	generatingOutput.SetBorder(true).
		SetBorderColor(panelColor).
		SetTitle(" post ").
		SetTitleColor(mutedColor).
		SetBorderPadding(1, 1, 2, 2)

	generatingScreenshots = tview.NewTextView().
		SetText(renderedScreenshotsText(appState.RenderedScreenshots)).
		SetTextColor(bodyColor).
		SetWrap(true).
		SetDynamicColors(true)
	generatingScreenshots.SetBorder(true).
		SetBorderColor(panelColor).
		SetTitle(" screenshots ").
		SetTitleColor(mutedColor).
		SetBorderPadding(1, 1, 2, 2)

	action := tview.NewTextView().
		SetText(" enter publish   r regenerate all   p post   i images   b back ").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)

	card := buildGeneratingCard(appState, generatingStatus, generatingMeta, generatingOutput, generatingScreenshots, action)
	layout := centeredPage(card)
	layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			pages.SwitchToPage("publish-confirm")
			return nil
		}
		if event.Rune() == 'r' {
			SetGenerating(app, env, appState)
			return nil
		}
		if event.Rune() == 'p' {
			runID := atomic.AddInt64(&generatingRunID, 1)
			setGeneratingLoading(appState, true, false)
			generatePost(app, appState, env, runID)
			return nil
		}
		if event.Rune() == 'i' {
			runID := atomic.AddInt64(&generatingRunID, 1)
			setGeneratingLoading(appState, false, true)
			generateScreenshots(app, appState, env, runID)
			return nil
		}
		if event.Rune() == 'b' {
			pages.SwitchToPage("analyzing-project")
			return nil
		}
		return event
	})

	return layout
}

func setGeneratingLoading(appState *state.AppState, post, screenshots bool) {
	if post {
		appState.GeneratedDraft = ""
	}
	if screenshots {
		appState.ScreenshotCandidates = nil
		appState.SelectedScreenshots = nil
		appState.RenderedScreenshots = nil
	}

	if generatingStatus != nil {
		switch {
		case post && screenshots:
			generatingStatus.SetText("⠸ generating post with Claude")
		case post:
			generatingStatus.SetText("⠸ regenerating post with Claude")
		case screenshots:
			generatingStatus.SetText("⠸ regenerating screenshots")
		}
	}
	if generatingMeta != nil {
		generatingMeta.SetText(generatingMetaText(appState))
	}
	if generatingOutput != nil {
		generatingOutput.SetText(generatingPostLoadingText(post))
	}
	if generatingScreenshots != nil {
		generatingScreenshots.SetText(generatingScreenshotLoadingText(post, screenshots))
	}
}

func generatingPostLoadingText(post bool) string {
	if post {
		return "Claude is drafting the post..."
	}

	return currentDraftText("")
}

func generatingScreenshotLoadingText(post, screenshots bool) string {
	switch {
	case post && screenshots:
		return "Screenshots will be selected after the draft is ready."
	case screenshots:
		return "Selecting screenshot candidates from the project..."
	default:
		return "No screenshot work running."
	}
}

func generatingMetaText(appState *state.AppState) string {
	promptSource := "full project overview"
	if len(appState.AnalysisFiles) > 0 {
		promptSource = "git diff detected"
	}

	return "source: " + promptSource
}

func generatePostAndScreenshots(app *tview.Application, appState *state.AppState, env *config.Env, runID int64) {
	go func() {
		generatedResponse, err := generatePostContent(appState, env)
		if err != nil {
			queueGenerationError(app, appState, runID, "✕ post generation failed", err)
			return
		}

		app.QueueUpdateDraw(func() {
			if atomic.LoadInt64(&generatingRunID) != runID {
				return
			}
			appState.GeneratedDraft = generatedResponse.Content
			if generatingStatus != nil {
				generatingStatus.SetText("✓ draft ready   ⠸ selecting screenshots")
			}
			if generatingMeta != nil && generatedResponse.TokenUsage != nil {
				generatingMeta.SetText(tokenUsageText(generatedResponse))
			}
			generatingOutput.SetText(currentDraftText(appState.GeneratedDraft))
			generatingScreenshots.SetText(renderedScreenshotsText(appState.RenderedScreenshots))
		})

		rendered, err := selectAndRenderScreenshots(appState, env)
		if err != nil {
			queueGenerationError(app, appState, runID, "✓ draft ready   ✕ screenshots failed", err)
			return
		}

		app.QueueUpdateDraw(func() {
			if atomic.LoadInt64(&generatingRunID) != runID {
				return
			}
			appState.RenderedScreenshots = rendered
			if generatingStatus != nil {
				generatingStatus.SetText(fmt.Sprintf("✓ draft ready   ✓ %d screenshots rendered", len(rendered)))
			}
			generatingOutput.SetText(currentDraftText(appState.GeneratedDraft))
			generatingScreenshots.SetText(renderedScreenshotsText(appState.RenderedScreenshots))
		})
	}()
}

func generatePost(app *tview.Application, appState *state.AppState, env *config.Env, runID int64) {
	go func() {
		generatedResponse, err := generatePostContent(appState, env)
		if err != nil {
			queueGenerationError(app, appState, runID, "✕ post generation failed", err)
			return
		}

		app.QueueUpdateDraw(func() {
			if atomic.LoadInt64(&generatingRunID) != runID {
				return
			}
			appState.GeneratedDraft = generatedResponse.Content
			if generatingStatus != nil {
				generatingStatus.SetText("✓ draft ready")
			}
			if generatingMeta != nil && generatedResponse.TokenUsage != nil {
				generatingMeta.SetText(tokenUsageText(generatedResponse))
			}
			generatingOutput.SetText(currentDraftText(appState.GeneratedDraft))
			generatingScreenshots.SetText(renderedScreenshotsText(appState.RenderedScreenshots))
		})
	}()
}

func generateScreenshots(app *tview.Application, appState *state.AppState, env *config.Env, runID int64) {
	go func() {
		if strings.TrimSpace(appState.GeneratedDraft) == "" {
			queueGenerationError(app, appState, runID, "✕ screenshots skipped", fmt.Errorf("generate a post before selecting screenshots"))
			return
		}

		rendered, err := selectAndRenderScreenshots(appState, env)
		if err != nil {
			queueGenerationError(app, appState, runID, "✕ screenshots failed", err)
			return
		}

		app.QueueUpdateDraw(func() {
			if atomic.LoadInt64(&generatingRunID) != runID {
				return
			}
			appState.RenderedScreenshots = rendered
			if generatingStatus != nil {
				generatingStatus.SetText(fmt.Sprintf("✓ %d screenshots rendered", len(rendered)))
			}
			generatingOutput.SetText(currentDraftText(appState.GeneratedDraft))
			generatingScreenshots.SetText(renderedScreenshotsText(appState.RenderedScreenshots))
		})
	}()
}

func generatePostContent(appState *state.AppState, env *config.Env) (ai.GeneratedResponse, error) {
	return ai.GeneratePost(appState.SelectedProject, env, appState.SelectedSeries)
}

func selectAndRenderScreenshots(appState *state.AppState, env *config.Env) ([]state.RenderedScreenshot, error) {
	candidates, err := projectanalysis.BuildScreenshotCandidates(appState.SelectedProject)
	if err != nil {
		return nil, err
	}

	appState.ScreenshotCandidates = candidates
	if len(candidates) == 0 {
		appState.SelectedScreenshots = nil
		return nil, nil
	}

	selected, err := ai.SelectScreenshots(appState.GeneratedDraft, candidates, env)
	if err != nil {
		return nil, err
	}

	selected = normalizeSelectedScreenshots(selected)
	if len(selected) == 0 {
		selected = fallbackScreenshotSelection(candidates, 3)
	}

	appState.SelectedScreenshots = selected
	return projectanalysis.RenderScreenshots(appState.SelectedProject, candidates, selected)
}

func normalizeSelectedScreenshots(selected []state.SelectedScreenshot) []state.SelectedScreenshot {
	if len(selected) > 3 {
		selected = selected[:3]
	}

	for index := range selected {
		if selected[index].Priority <= 0 {
			selected[index].Priority = index + 1
		}
	}

	return selected
}

func fallbackScreenshotSelection(candidates []state.ScreenshotCandidate, limit int) []state.SelectedScreenshot {
	if len(candidates) < limit {
		limit = len(candidates)
	}

	selected := make([]state.SelectedScreenshot, 0, limit)
	for index := 0; index < limit; index++ {
		selected = append(selected, state.SelectedScreenshot{
			CandidateID: candidates[index].ID,
			Priority:    index + 1,
			Caption:     fmt.Sprintf("Code screenshot %d", index+1),
			Reason:      "Fallback selection because Claude did not choose screenshots",
		})
	}

	return selected
}

func queueGenerationError(app *tview.Application, appState *state.AppState, runID int64, status string, err error) {
	app.QueueUpdateDraw(func() {
		if atomic.LoadInt64(&generatingRunID) != runID {
			return
		}
		if generatingStatus != nil {
			generatingStatus.SetText(status)
		}
		if strings.TrimSpace(appState.GeneratedDraft) != "" {
			if generatingOutput != nil {
				generatingOutput.SetText(currentDraftText(appState.GeneratedDraft))
			}
			if generatingScreenshots != nil {
				generatingScreenshots.SetText(renderedScreenshotsText(appState.RenderedScreenshots) + "\n\nerror: " + err.Error())
			}
			return
		}
		if generatingOutput != nil {
			generatingOutput.SetText("error: " + err.Error())
		}
	})
}

func tokenUsageText(generatedResponse ai.GeneratedResponse) string {
	return fmt.Sprintf(
		"tokens: %d input · %d output · %d total",
		generatedResponse.InputToken,
		generatedResponse.OutputToken,
		generatedResponse.TotalToken,
	)
}

func currentDraftText(draft string) string {
	if strings.TrimSpace(draft) == "" {
		return "Waiting for draft..."
	}

	return draft
}

func renderedScreenshotsText(rendered []state.RenderedScreenshot) string {
	if len(rendered) == 0 {
		return "No screenshots rendered yet."
	}

	var b strings.Builder
	for index, image := range rendered {
		fmt.Fprintf(&b, "  %d. %s:%d-%d\n", index+1, image.File, image.StartLine, image.EndLine)
		if image.Caption != "" {
			fmt.Fprintf(&b, "     %s\n", image.Caption)
		}
		fmt.Fprintf(&b, "     %s\n", image.ImagePath)
	}

	return b.String()
}

func buildGeneratingCard(appState *state.AppState, status, meta, output, screenshots, action tview.Primitive) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 1, 0, false).
		AddItem(HeaderContainer(generatingTitle(appState)), 5, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(status, 1, 0, false).
		AddItem(meta, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(output, 0, 7, true).
		AddItem(nil, 1, 0, false).
		AddItem(screenshots, 0, 3, false).
		AddItem(nil, 0, 1, false).
		AddItem(action, 1, 0, false).
		AddItem(nil, 1, 0, false)
}

func generatingTitle(appState *state.AppState) string {
	if appState.SelectedSeries != nil && appState.SelectedSeries.Name != "" {
		return appState.SelectedSeries.Name
	}

	return "generating"
}
