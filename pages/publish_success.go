package pages

import (
	"fmt"
	"linkedin-bot/state"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var publishSuccessOutput *tview.TextView

func BuildPublishSuccessScreen(app *tview.Application, pages *tview.Pages, appState *state.AppState) tview.Primitive {
	publishSuccessOutput = tview.NewTextView().
		SetText(publishSuccessText(appState)).
		SetTextColor(bodyColor).
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true)

	card := centeredPage(publishSuccessOutput)
	card.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Rune() {
		case 'n':
			appState.GeneratedDraft = ""
			appState.ScreenshotCandidates = nil
			appState.SelectedScreenshots = nil
			appState.RenderedScreenshots = nil
			pages.SwitchToPage("select-project")
			return nil
		case 'h':
			pages.SwitchToPage("select-series")
			return nil
		case 'q':
			app.Stop()
			return nil
		}

		return event
	})

	return card
}

func SetPublishSuccess(appState *state.AppState) {
	if publishSuccessOutput != nil {
		publishSuccessOutput.SetText(publishSuccessText(appState))
	}
}

func publishSuccessText(appState *state.AppState) string {
	return "\n\n" +
		generatingTitle(appState) + "\n" +
		"___________________\n\n\n" +
		"✓  posted to LinkedIn successfully\n\n" +
		publishedPostText(appState) + "\n\n" +
		seriesProgressText(appState.SelectedSeries) + "\n\n\n" +
		"n new post        h home        q quit"
}

func publishedPostText(appState *state.AppState) string {
	if appState.PublishedPostID == "" {
		return "LinkedIn accepted the post."
	}

	if url := linkedInPostURL(appState.PublishedPostID); url != "" {
		return url
	}

	return appState.PublishedPostID
}

func linkedInPostURL(postID string) string {
	postID = strings.TrimSpace(postID)
	if postID == "" {
		return ""
	}
	if strings.HasPrefix(postID, "http://") || strings.HasPrefix(postID, "https://") {
		return postID
	}
	if strings.HasPrefix(postID, "urn:li:") {
		return "https://www.linkedin.com/feed/update/" + postID
	}

	return ""
}

func seriesProgressText(series *state.Series) string {
	if series == nil || series.Type == state.SeriesRandom {
		return "post published"
	}

	switch series.Type {
	case state.SeriesStructured:
		remaining := series.Total - series.CurrentPost
		if remaining < 0 {
			remaining = 0
		}
		if series.Total > 0 {
			return fmt.Sprintf("Day %d/%d posted  -  %d days remaining", series.CurrentPost, series.Total, remaining)
		}
		return fmt.Sprintf("Day %d posted", series.CurrentPost)
	case state.SeriesOpenEnded:
		return fmt.Sprintf("Post %d published in this series", series.CurrentPost)
	default:
		return "post published"
	}
}
