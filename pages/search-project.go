package pages

import (
	"linkedin-bot/state"
	"os"
	"path/filepath"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/sahilm/fuzzy"
)

var (
	allProjects    []string
	projectsLoaded bool
	currentQuery   string
	currentMatches []string
	searchList     *tview.List
	searchApp      *tview.Application
)

func BuildSearchProjectScreen(app *tview.Application, pages *tview.Pages, appState *state.AppState) tview.Primitive {
	searchApp = app

	// input field
	input := tview.NewInputField().
		SetLabel("> ").
		SetLabelColor(brandColor).
		SetFieldBackgroundColor(tcell.ColorDefault).
		SetFieldWidth(50)

	// results list
	searchList = tview.NewList().
		SetHighlightFullLine(true).
		SetSelectedTextColor(brandColor).
		SetSelectedBackgroundColor(tcell.ColorDefault).
		ShowSecondaryText(false)

	searchList.AddItem("scanning projects...", "", 0, nil)

	// wire input to fuzzy search
	input.SetChangedFunc(func(text string) {
		currentQuery = text
		updateSearchResults()
	})

	projectData := tview.NewTextView().
		SetText("project: " + appState.SelectedProject)

	setSelectedProject := func(projectPath string) {
		appState.SelectedProject = projectPath
		projectData.SetText("project: " + projectPath)
	}

	// wire list selection
	searchList.SetSelectedFunc(func(index int, _ string, _ string, _ rune) {
		if index >= 0 && index < len(currentMatches) {
			projectPath := currentMatches[index]
			setSelectedProject(projectPath)
			saveRecentProject(projectPath)
			pages.SwitchToPage("analyzing-project")
		}
	})

	searchList.SetChangedFunc(func(index int, _ string, _ string, _ rune) {
		if index >= 0 && index < len(currentMatches) {
			setSelectedProject(currentMatches[index])
		}
	})

	// scan projects in background
	go func() {
		dirs, _ := findProjects()
		app.QueueUpdateDraw(func() {
			allProjects = dirs
			projectsLoaded = true
			updateSearchResults()
		})
	}()

	// layout
	hint := tview.NewTextView().
		SetText("matches folders in your home directory").
		SetTextColor(mutedColor)

	card := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 4, 0, false).
		AddItem(HeaderContainer("search project"), 5, 0, false).
		AddItem(nil, 2, 0, false).
		AddItem(hint, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(input, 1, 0, true).
		AddItem(nil, 1, 0, false).
		AddItem(searchList, 10, 0, false).
		AddItem(nil, 2, 0, false).
		AddItem(projectData, 2, 0, false).
		AddItem(nil, 2, 0, false).
		AddItem(actionBar("↑↓ navigate   enter select   esc back"), 1, 0, false).
		AddItem(nil, 1, 0, false)

	focusables := []tview.Primitive{input, searchList}
	focusIndex := 0

	card.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event = elementFocusTab(app, event, focusables, &focusIndex); event == nil {
			return nil
		}
		if event.Key() == tcell.KeyEscape {
			pages.SwitchToPage("select-project")
			return nil
		}
		return event
	})

	return tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(nil, 0, 1, false).
		AddItem(card, 70, 0, true).
		AddItem(nil, 0, 1, false)
}

func updateSearchResults() {
	if searchList == nil {
		return
	}

	if !projectsLoaded {
		return
	}

	searchList.Clear()

	if currentQuery == "" {
		currentMatches = allProjects
	} else {
		matches := fuzzy.Find(currentQuery, allProjects)
		currentMatches = make([]string, len(matches))
		for i, m := range matches {
			currentMatches[i] = m.Str
		}
	}

	if len(currentMatches) == 0 {
		searchList.AddItem("no projects found", "", 0, nil)
		return
	}

	for _, p := range currentMatches {
		searchList.AddItem(p, "", 0, nil)
	}
}

func saveRecentProject(projectPath string) {
	projects, err := state.LoadProjects()
	if err != nil {
		projects = []*state.RecentProject{}
	}

	now := time.Now()
	updated := false
	for _, project := range projects {
		if project.Path == projectPath {
			project.LastUsedAt = now
			updated = true
			break
		}
	}

	if !updated {
		projects = append(projects, &state.RecentProject{
			Path:       projectPath,
			LastUsedAt: now,
		})
	}

	_ = state.SaveProjects(projects)
}

func findProjects() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	skipDirs := map[string]bool{
		"node_modules": true,
		"vendor":       true,
		"venv":         true,
		"__pycache__":  true,
		"target":       true,
		"coverage":     true,
	}

	var projects []string

	err = filepath.WalkDir(home, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !entry.IsDir() {
			return nil
		}
		if path == home {
			return nil
		}
		if entry.Name()[0] == '.' || skipDirs[entry.Name()] {
			return filepath.SkipDir
		}

		if isGitRepository(path) {
			projects = append(projects, path)
			return filepath.SkipDir
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return projects, nil
}
