package pages

import (
	"fmt"
	"linkedin-bot/state"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var publishConfirmPost *tview.TextView
var publishConfirmMeta *tview.TextView

func SetPublishConfirm(appState *state.AppState) {
	if publishConfirmPost != nil {
		publishConfirmPost.SetText(currentDraftText(appState.GeneratedDraft))
	}
	if publishConfirmMeta != nil {
		publishConfirmMeta.SetText(publishConfirmMetaText(appState))
	}
}

func BuildPublishConfirmScreen(pages *tview.Pages, appState *state.AppState) tview.Primitive {
	publishConfirmMeta = tview.NewTextView().
		SetText(publishConfirmMetaText(appState)).
		SetTextColor(mutedColor).
		SetWrap(true)

	publishConfirmPost = tview.NewTextView().
		SetText(currentDraftText(appState.GeneratedDraft)).
		SetTextColor(bodyColor).
		SetWrap(true).
		SetDynamicColors(true)
	publishConfirmPost.SetBorder(true).
		SetBorderColor(panelColor).
		SetTitle(" final post ").
		SetTitleColor(mutedColor).
		SetBorderPadding(1, 1, 2, 2)

	action := tview.NewTextView().
		SetText(" enter publish   b back ").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)

	card := buildPublishConfirmCard(appState, publishConfirmMeta, publishConfirmPost, action)
	layout := centeredPage(card)
	layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			if strings.TrimSpace(appState.GeneratedDraft) == "" {
				if publishConfirmMeta != nil {
					publishConfirmMeta.SetText("No generated post is ready yet. Press b to go back.")
				}
				return nil
			}
			pages.SwitchToPage("publishing")
			return nil
		}
		if event.Rune() == 'b' || event.Key() == tcell.KeyEsc {
			pages.SwitchToPage("generating")
			return nil
		}

		return event
	})

	return layout
}

func buildPublishConfirmCard(appState *state.AppState, meta, post, action tview.Primitive) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 1, 0, false).
		AddItem(HeaderContainer(generatingTitle(appState)), 5, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(meta, 5, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(post, 0, 1, true).
		AddItem(nil, 1, 0, false).
		AddItem(action, 1, 0, false).
		AddItem(nil, 1, 0, false)
}

func publishConfirmMetaText(appState *state.AppState) string {
	imageCount := len(renderedImagePaths(appState.RenderedScreenshots))
	var b strings.Builder

	fmt.Fprintf(&b, "Ready to publish to LinkedIn.\n")
	fmt.Fprintf(&b, "Images: %d\n", imageCount)

	if imageCount > 0 {
		b.WriteString("Screenshots:\n")
		for index, image := range appState.RenderedScreenshots {
			if strings.TrimSpace(image.ImagePath) == "" {
				continue
			}
			fmt.Fprintf(&b, "  %d. %s:%d-%d\n", index+1, image.File, image.StartLine, image.EndLine)
		}
	}

	return b.String()
}
