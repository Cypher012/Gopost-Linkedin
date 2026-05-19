package pages

import (
	"fmt"
	"linkedin-bot/state"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const maxSelectedImages = 3

var screenshotSearchInput *tview.InputField
var screenshotList *tview.List
var screenshotSelectedOutput *tview.TextView
var screenshotCandidates []string
var screenshotFiltered []string

func SetSelectScreenshots(appState *state.AppState) {
	screenshotCandidates = findScreenshotImages(appState.SelectedProject)
	updateScreenshotList(appState, "")
	updateSelectedScreenshotOutput(appState)
}

func BuildSelectScreenshotsScreen(app *tview.Application, pages *tview.Pages, appState *state.AppState) tview.Primitive {
	screenshotSearchInput = tview.NewInputField().
		SetLabel("search: ").
		SetFieldWidth(48).
		SetLabelColor(brandColor).
		SetFieldTextColor(bodyColor).
		SetFieldBackgroundColor(tcell.ColorDefault)

	screenshotList = tview.NewList().
		ShowSecondaryText(false).
		SetMainTextColor(bodyColor).
		SetSelectedTextColor(brandColor).
		SetSelectedBackgroundColor(tcell.ColorDefault)

	screenshotSelectedOutput = tview.NewTextView().
		SetTextColor(bodyColor).
		SetWrap(true)
	screenshotSelectedOutput.SetBorder(true).
		SetBorderColor(panelColor).
		SetTitle(" selected ").
		SetTitleColor(mutedColor).
		SetBorderPadding(1, 1, 2, 2)

	screenshotSearchInput.SetChangedFunc(func(text string) {
		updateScreenshotList(appState, text)
	})

	screenshotList.SetSelectedFunc(func(index int, _ string, _ string, _ rune) {
		toggleSelectedScreenshot(appState, screenshotPathAt(index))
		updateScreenshotList(appState, screenshotSearchInput.GetText())
		updateSelectedScreenshotOutput(appState)
	})

	action := tview.NewTextView().
		SetText(" tab focus   enter select   c continue   b back ").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)

	card := buildSelectScreenshotsCard(screenshotSearchInput, screenshotList, screenshotSelectedOutput, action)
	layout := centeredPage(card)
	focusables := []tview.Primitive{screenshotSearchInput, screenshotList}
	focusIndex := 0

	layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event = elementFocusTab(app, event, focusables, &focusIndex); event == nil {
			return nil
		}
		if focusIndex != 0 && event.Rune() == 'c' {
			pages.SwitchToPage("publish-confirm")
			return nil
		}
		if (focusIndex != 0 && event.Rune() == 'b') || event.Key() == tcell.KeyEsc {
			pages.SwitchToPage("generating")
			return nil
		}

		return event
	})

	return layout
}

func buildSelectScreenshotsCard(search, list, selected, action tview.Primitive) *tview.Flex {
	content := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(list, 0, 3, true).
		AddItem(nil, 2, 0, false).
		AddItem(selected, 0, 2, false)

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 1, 0, false).
		AddItem(HeaderContainer("select screenshots"), 5, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(search, 1, 0, true).
		AddItem(nil, 1, 0, false).
		AddItem(content, 0, 1, true).
		AddItem(nil, 1, 0, false).
		AddItem(action, 1, 0, false).
		AddItem(nil, 1, 0, false)
}

func updateScreenshotList(appState *state.AppState, query string) {
	if screenshotList == nil {
		return
	}

	screenshotList.Clear()
	screenshotFiltered = filterScreenshotCandidates(screenshotCandidates, query)

	if len(screenshotFiltered) == 0 {
		screenshotList.AddItem("No images found", "", 0, nil)
		return
	}

	for _, path := range screenshotFiltered {
		prefix := "○"
		if selectedImagePath(appState, path) {
			prefix = "●"
		}
		screenshotList.AddItem(prefix+" "+displayPath(path), "", 0, nil)
	}
}

func updateSelectedScreenshotOutput(appState *state.AppState) {
	if screenshotSelectedOutput == nil {
		return
	}

	if len(appState.SelectedImagePaths) == 0 {
		screenshotSelectedOutput.SetText("No screenshots selected.\n\nYou can publish without images, or select up to 3.")
		return
	}

	var b strings.Builder
	for index, path := range appState.SelectedImagePaths {
		fmt.Fprintf(&b, "%d. %s\n", index+1, displayPath(path))
	}
	screenshotSelectedOutput.SetText(b.String())
}

func screenshotPathAt(index int) string {
	if index < 0 || index >= len(screenshotFiltered) {
		return ""
	}

	return screenshotFiltered[index]
}

func toggleSelectedScreenshot(appState *state.AppState, path string) {
	if strings.TrimSpace(path) == "" {
		return
	}

	for index, selected := range appState.SelectedImagePaths {
		if selected == path {
			appState.SelectedImagePaths = append(appState.SelectedImagePaths[:index], appState.SelectedImagePaths[index+1:]...)
			return
		}
	}

	if len(appState.SelectedImagePaths) >= maxSelectedImages {
		return
	}

	appState.SelectedImagePaths = append(appState.SelectedImagePaths, path)
}

func selectedImagePath(appState *state.AppState, path string) bool {
	for _, selected := range appState.SelectedImagePaths {
		if selected == path {
			return true
		}
	}

	return false
}

func filterScreenshotCandidates(paths []string, query string) []string {
	query = strings.TrimSpace(strings.ToLower(query))
	if query == "" {
		return paths
	}

	filtered := []string{}
	for _, path := range paths {
		if fuzzyMatch(strings.ToLower(path), query) {
			filtered = append(filtered, path)
		}
	}

	return filtered
}

func fuzzyMatch(value, query string) bool {
	position := 0
	for _, char := range query {
		found := false
		for position < len(value) {
			if rune(value[position]) == char {
				position++
				found = true
				break
			}
			position++
		}
		if !found {
			return false
		}
	}

	return true
}

func findScreenshotImages(projectPath string) []string {
	roots := screenshotSearchRoots(projectPath)
	seen := map[string]bool{}
	images := []string{}

	for _, root := range roots {
		root = expandHome(root)
		if root == "" || seen[root] {
			continue
		}
		seen[root] = true

		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}

		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if entry.IsDir() {
				if entry.Name() == ".git" || entry.Name() == "node_modules" || entry.Name() == ".gocache" {
					return filepath.SkipDir
				}
				return nil
			}
			if isImageFile(path) {
				images = append(images, path)
			}
			return nil
		})
	}

	sort.Strings(images)
	return images
}

func screenshotSearchRoots(projectPath string) []string {
	home, _ := os.UserHomeDir()
	return []string{
		filepath.Join(home, ".gopost", "screenshots"),
		filepath.Join(home, "Pictures", "Screenshots"),
		filepath.Join(home, "Pictures"),
		filepath.Join(home, "Downloads"),
		projectPath,
	}
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, strings.TrimPrefix(path, "~/"))
	}

	return path
}

func isImageFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".webp":
		return true
	default:
		return false
	}
}
