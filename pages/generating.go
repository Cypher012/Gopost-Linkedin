package pages

import (
	"fmt"
	"linkedin-bot/ai"
	"linkedin-bot/config"
	"linkedin-bot/state"
	"strings"
	"sync/atomic"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var generatingOutput *tview.TextView
var generatingStatus *tview.TextView
var generatingMeta *tview.TextView
var generatingRunID int64

func SetGenerating(app *tview.Application, env *config.Env, appState *state.AppState) {
	if generatingOutput == nil {
		return
	}

	runID := atomic.AddInt64(&generatingRunID, 1)
	setGeneratingLoading(appState)
	generatePost(app, appState, env, runID)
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

	action := tview.NewTextView().
		SetText(" enter screenshots   r regenerate   b back ").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)

	card := buildGeneratingCard(appState, generatingStatus, generatingMeta, generatingOutput, action)
	layout := centeredPage(card)
	layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			pages.SwitchToPage("select-screenshots")
			return nil
		}
		if event.Rune() == 'r' {
			SetGenerating(app, env, appState)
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

func setGeneratingLoading(appState *state.AppState) {
	appState.GeneratedDraft = ""
	appState.SelectedImagePaths = nil

	if generatingStatus != nil {
		generatingStatus.SetText("⠸ generating post with Claude")
	}
	if generatingMeta != nil {
		generatingMeta.SetText(generatingMetaText(appState))
	}
	if generatingOutput != nil {
		generatingOutput.SetText("Claude is drafting the post...")
	}
}

func generatingMetaText(appState *state.AppState) string {
	promptSource := "full project overview"
	if len(appState.AnalysisFiles) > 0 {
		promptSource = "git diff detected"
	}

	return "source: " + promptSource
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
		})
	}()
}

func generatePostContent(appState *state.AppState, env *config.Env) (ai.GeneratedResponse, error) {
	return ai.GeneratePost(appState.SelectedProject, env, appState.SelectedSeries)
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

func buildGeneratingCard(appState *state.AppState, status, meta, output, action tview.Primitive) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 1, 0, false).
		AddItem(HeaderContainer(generatingTitle(appState)), 5, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(status, 1, 0, false).
		AddItem(meta, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(output, 0, 1, true).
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
