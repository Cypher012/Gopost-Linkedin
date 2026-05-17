package pages

import (
	"fmt"
	"linkedin-bot/state"
	"os"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func slugify(name string) string {
	lower := strings.ToLower(name)
	return strings.ReplaceAll(lower, " ", "-")
}

func HeaderContainer(subTitle string) *tview.Flex {
	sub := "› " + subTitle
	if sub == "" {
		sub = ""
	}

	headerText := tview.NewTextView().
		SetText(diamond + "  gopost " + sub).
		SetTextAlign(tview.AlignCenter).
		SetTextColor(brandColor)

	headerBox := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 1, 0, false).
		AddItem(headerText, 1, 0, false).
		AddItem(nil, 1, 0, false)
	headerBox.SetBorder(true).
		SetBorderColor(brandColor).
		// SetTitle(" linkedin oauth ").
		// SetTitleColor(brandColor).
		// SetTitleAlign(tview.AlignCenter).
		SetBorderPadding(0, 0, 2, 2)

	return headerBox
}

func showModal(pages *tview.Pages, text string, done func()) {
	modal := tview.NewModal().
		SetText(text).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(_ int, _ string) {
			pages.HidePage("modal")
			if done != nil {
				done()
			}
		})
	pages.AddPage("modal", modal, false, true)
}

func SetOAuthManualURL(authURL string) {
	if oauthManualLink == nil {
		return
	}

	oauthManualLink.SetText("Browser did not open?\n\n" + authURL)
}

func SetAuthSuccessConfig(cfg *state.AuthConfig) {
	name := "Unknown user"
	email := "No email available"
	tokenExpiry := "unknown"

	if cfg != nil {
		name = cfg.Name
		email = cfg.Email
		tokenExpiry = cfg.TokenExpiry.Format("Jan 2")
	}

	if authSuccessSummary == nil {
		return
	}

	authSuccessSummary.SetText(fmt.Sprintf(` ✓ LinkedIn connected

  Signed in as %s
  %s  ·  token expires %s

  You're ready to turn your latest code change into a polished post.
`, name, email, tokenExpiry))
}

func actionBar(text string) *tview.TextView {
	return tview.NewTextView().
		SetText(text).
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)
}

func centeredPage(content tview.Primitive) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(nil, 0, 1, false).
		AddItem(content, 70, 0, true).
		AddItem(nil, 0, 1, false)
}

func checkboxList(items []string, selectedIndex int, onChanged func(index int)) *tview.List {
	list := tview.NewList()
	list.SetHighlightFullLine(true).
		SetSelectedTextColor(brandColor).
		SetSelectedBackgroundColor(tcell.ColorDefault)

	updateCheckboxList(list, items, selectedIndex, onChanged)

	return list
}

func updateCheckboxList(list *tview.List, items []string, selectedIndex int, onChanged func(index int)) {
	list.SetChangedFunc(nil)
	list.Clear()

	if len(items) == 0 {
		return
	}

	if selectedIndex < 0 || selectedIndex >= len(items) {
		selectedIndex = 0
	}

	for _, item := range items {
		list.AddItem(item, "", 0, nil)
	}

	updateList := func(currentIndex int) {
		for i, item := range items {
			prefix := "○ "
			if i == currentIndex {
				prefix = "● "
			}
			list.SetItemText(i, prefix+item, "")
		}
	}

	updateList(selectedIndex)
	list.SetCurrentItem(selectedIndex)
	list.SetChangedFunc(func(index int, main, secondary string, shortcut rune) {
		updateList(index)
		if onChanged != nil {
			onChanged(index)
		}
	})
	list.SetSelectedFunc(func(index int, main, secondary string, shortcut rune) {
		updateList(index)
		if onChanged != nil {
			onChanged(index)
		}
	})
}

func elementFocusTab(app *tview.Application, event *tcell.EventKey, focusables []tview.Primitive, focusIndex *int) *tcell.EventKey {
	if len(focusables) == 0 {
		return event
	}

	if event.Key() == tcell.KeyTab {
		*focusIndex = (*focusIndex + 1) % len(focusables)
		app.SetFocus(focusables[*focusIndex])
		return nil
	}
	if event.Key() == tcell.KeyBacktab {
		*focusIndex = (*focusIndex - 1 + len(focusables)) % len(focusables)
		app.SetFocus(focusables[*focusIndex])
		return nil
	}
	return event
}

func isGitRepository(projectPath string) bool {
	if projectPath == "" {
		return false
	}

	gitPath := filepath.Join(projectPath, ".git")
	info, err := os.Stat(gitPath)
	return err == nil && info.IsDir()
}
