package pages

import (
	"fmt"
	"linkedin-bot/publisher"
	"linkedin-bot/state"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var publishingOutput *tview.TextView
var publishingRunID int64
var publishingActive int32

func SetPublishing(app *tview.Application, pages *tview.Pages, appState *state.AppState) {
	if publishingOutput == nil {
		return
	}

	if !atomic.CompareAndSwapInt32(&publishingActive, 0, 1) {
		publishingOutput.SetText(publishingText(appState, "⠸ publishing already in progress...", "esc cancel"))
		return
	}

	runID := atomic.AddInt64(&publishingRunID, 1)
	publishingOutput.SetText(publishingText(appState, "⠸ preparing LinkedIn post...", "esc cancel"))
	startPublishing(app, pages, appState, runID)
}

func BuildPublishingScreen(app *tview.Application, pages *tview.Pages, appState *state.AppState) tview.Primitive {
	publishingOutput = tview.NewTextView().
		SetText(publishingText(appState, "waiting to publish...", "esc cancel")).
		SetTextColor(bodyColor).
		SetTextAlign(tview.AlignLeft).
		SetWrap(true).
		SetDynamicColors(true)
	publishingOutput.SetBorder(true).
		SetBorderColor(panelColor).
		SetTitle(" publishing ").
		SetTitleColor(mutedColor).
		SetBorderPadding(1, 1, 2, 2)

	card := centeredPage(publishingOutput)
	card.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc {
			atomic.AddInt64(&publishingRunID, 1)
			pages.SwitchToPage("generating")
			return nil
		}
		switch event.Rune() {
		case 'b':
			atomic.AddInt64(&publishingRunID, 1)
			pages.SwitchToPage("generating")
			return nil
		case 'h':
			atomic.AddInt64(&publishingRunID, 1)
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

func startPublishing(app *tview.Application, pages *tview.Pages, appState *state.AppState, runID int64) {
	go func() {
		defer atomic.StoreInt32(&publishingActive, 0)

		auth, err := state.LoadAuthConfig()
		if err != nil {
			setPublishingError(app, appState, runID, err)
			return
		}
		if auth == nil || strings.TrimSpace(auth.AccessToken) == "" || strings.TrimSpace(auth.LinkedInURN) == "" {
			setPublishingError(app, appState, runID, fmt.Errorf("LinkedIn auth is missing"))
			return
		}
		if strings.TrimSpace(appState.GeneratedDraft) == "" {
			setPublishingError(app, appState, runID, fmt.Errorf("no generated post to publish"))
			return
		}

		imagePaths := selectedImagePaths(appState)
		assets := []string{}

		for index, imagePath := range imagePaths {
			setPublishingStep(app, appState, runID, fmt.Sprintf("⠸ uploading image %d/%d...", index+1, len(imagePaths)))

			asset, uploadURL, err := publisher.RegisterImageUpload(auth.AccessToken, auth.LinkedInURN)
			if err != nil {
				setPublishingError(app, appState, runID, err)
				return
			}
			if err := publisher.UploadImage(uploadURL, auth.AccessToken, imagePath); err != nil {
				setPublishingError(app, appState, runID, err)
				return
			}

			assets = append(assets, asset)
		}

		if len(imagePaths) > 0 {
			setPublishingStep(app, appState, runID, "✓ uploading images")
		}

		setPublishingStep(app, appState, runID, "⠸ posting to LinkedIn...")
		postID, err := publisher.PostWithAssets(auth.AccessToken, auth.LinkedInURN, appState.GeneratedDraft, assets)
		if err != nil {
			setPublishingError(app, appState, runID, err)
			return
		}

		markSeriesPosted(appState, postID)
		cleanupPublishedScreenshots(appState, imagePaths)
		setPublishingStep(app, appState, runID, "✓ posted successfully")

		app.QueueUpdateDraw(func() {
			if atomic.LoadInt64(&publishingRunID) != runID {
				return
			}
			pages.SwitchToPage("publish-success")
		})
	}()
}

func selectedImagePaths(appState *state.AppState) []string {
	paths := []string{}
	for _, path := range appState.SelectedImagePaths {
		if strings.TrimSpace(path) != "" {
			paths = append(paths, path)
		}
	}

	return paths
}

func markSeriesPosted(appState *state.AppState, postID string) {
	appState.PublishedPostID = postID

	if appState.SelectedSeries == nil || appState.SelectedSeries.Type == state.SeriesRandom {
		return
	}

	appState.SelectedSeries.CurrentPost++
	appState.SelectedSeries.LastPostedAt = time.Now()
	appState.SelectedSeries.LastPostID = postID
	_ = state.SaveSeries(appState.SelectedSeries)
}

func cleanupPublishedScreenshots(appState *state.AppState, imagePaths []string) {
	for _, imagePath := range imagePaths {
		if isGopostScreenshot(imagePath) {
			_ = os.Remove(imagePath)
		}
	}

	appState.SelectedImagePaths = nil
}

func isGopostScreenshot(path string) bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}

	screenshotDir := filepath.Join(home, ".gopost", "screenshots")
	rel, err := filepath.Rel(screenshotDir, path)
	if err != nil {
		return false
	}

	return rel != "." && !strings.HasPrefix(rel, "..")
}

func setPublishingStep(app *tview.Application, appState *state.AppState, runID int64, step string) {
	app.QueueUpdateDraw(func() {
		if atomic.LoadInt64(&publishingRunID) != runID {
			return
		}
		publishingOutput.SetText(publishingText(appState, step, "esc cancel"))
	})
}

func setPublishingError(app *tview.Application, appState *state.AppState, runID int64, err error) {
	app.QueueUpdateDraw(func() {
		if atomic.LoadInt64(&publishingRunID) != runID {
			return
		}
		publishingOutput.SetText(publishingResultText(appState, "✕ publishing failed", err.Error(), "b back        h home        q quit"))
	})
}

func publishingText(appState *state.AppState, status, action string) string {
	return generatingTitle(appState) + "\n" +
		"___________________\n\n" +
		"publishing to LinkedIn...\n\n" +
		status + "\n\n" +
		action
}

func publishingResultText(appState *state.AppState, title, detail, action string) string {
	return generatingTitle(appState) + "\n" +
		"___________________\n\n" +
		title + "\n\n" +
		detail + "\n\n" +
		action
}
