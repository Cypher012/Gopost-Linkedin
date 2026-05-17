package pages

import (
	"linkedin-bot/state"
	"sort"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func BuildSelectProjectScreen(app *tview.Application, pages *tview.Pages, appState *state.AppState) tview.Primitive {
	projects, err := loadRecentProjects()
	if err != nil {
		return nil
	}

	if len(projects) > 0 {
		appState.SelectedProject = projects[0].Path
	}

	projectData := tview.NewTextView().
		SetText("project: " + appState.SelectedProject)

	setSelectedProject := func(projectPath string) {
		appState.SelectedProject = projectPath
		projectData.SetText("project: " + projectPath)
	}

	recentProjectsRow, projectsPrimitive := buildRecentProjectsSection(projects, setSelectedProject)

	if len(projects) == 0 {
		projectData.SetText("")
	}

	action := tview.NewTextView().
		SetText("↑↓ choose project  enter continue / search  b back ").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)

	card := buildSelectProjectCard(recentProjectsRow, projectData, action)
	focusables := []tview.Primitive{projectsPrimitive}
	focusIndex := 0

	card.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event = elementFocusTab(app, event, focusables, &focusIndex); event == nil {
			return nil
		}
		if event.Key() == tcell.KeyEnter {
			syncCurrentRecentProject(projectsPrimitive, projects, setSelectedProject)
			pages.SwitchToPage("analyzing-project")
			return nil
		}
		if event.Rune() == 'b' {
			pages.SwitchToPage("select-series")
			return nil
		}
		if event.Rune() == '/' {
			pages.SwitchToPage("search-project")
		}
		return event
	})

	layout := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(nil, 0, 1, false).
		AddItem(card, 70, 0, true).
		AddItem(nil, 0, 1, false)

	return layout
}

func syncCurrentRecentProject(projectsPrimitive tview.Primitive, projects []*state.RecentProject, selectProject func(projectPath string)) {
	projectList, ok := projectsPrimitive.(*tview.List)
	if !ok || len(projects) == 0 {
		return
	}

	index := projectList.GetCurrentItem()
	if index >= 0 && index < len(projects) {
		selectProject(projects[index].Path)
	}
}

func loadRecentProjects() ([]*state.RecentProject, error) {
	projects, err := state.LoadProjects()
	if err != nil {
		return nil, err
	}

	gitFolders := make([]*state.RecentProject, 0, len(projects))
	for _, project := range projects {
		if isGitRepository(project.Path) {
			gitFolders = append(gitFolders, project)
		}
	}

	sort.Slice(gitFolders, func(i, j int) bool {
		return gitFolders[i].LastUsedAt.After(gitFolders[j].LastUsedAt)
	})

	if len(gitFolders) > 5 {
		gitFolders = gitFolders[:5]
	}

	return gitFolders, nil
}

func buildRecentProjectsSection(projects []*state.RecentProject, selectProject func(projectPath string)) (tview.Primitive, tview.Primitive) {
	projectsPrimitive, projectsPrimitiveHeight := recentProjectsList(projects, selectProject)

	recentProjectsParagraph := tview.NewTextView().
		SetText("recent projects?").
		SetTextColor(brandColor)

	recentProjectsContainer := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(recentProjectsParagraph, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(projectsPrimitive, projectsPrimitiveHeight, 0, true)

	recentProjectsRow := tview.NewFlex().
		AddItem(recentProjectsContainer, 60, 0, true).
		AddItem(nil, 0, 1, false).
		AddItem(nil, 0, 1, false)

	return recentProjectsRow, projectsPrimitive
}

func recentProjectsList(projects []*state.RecentProject, selectProject func(projectPath string)) (tview.Primitive, int) {
	if len(projects) == 0 {
		emptyText := tview.NewTextView().
			SetText("no recent project").
			SetTextColor(mutedColor)
		return emptyText, 1
	}

	projectPathList := []string{}
	for _, project := range projects {
		projectPathList = append(projectPathList, project.Path)
	}

	projectList := checkboxList(projectPathList, 0, func(index int) {
		if index >= 0 && index < len(projects) {
			selectProject(projects[index].Path)
		}
	})

	return projectList, 10
}

func buildSelectProjectCard(recentProjectsRow, projectData, action tview.Primitive) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 4, 0, false).
		AddItem(HeaderContainer("select project"), 5, 0, false).
		AddItem(nil, 2, 0, false).
		AddItem(recentProjectsRow, 12, 0, true).
		AddItem(nil, 1, 0, false).
		AddItem(projectData, 2, 0, false).
		AddItem(nil, 3, 0, false).
		AddItem(action, 1, 0, false).
		AddItem(nil, 1, 0, false)
}
