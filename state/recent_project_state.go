package state

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func projectsFile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".gopost", "projects.json"), nil
}

func SaveProjects(projects []*RecentProject) error {
	path, err := projectsFile()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(projects, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func LoadProjects() ([]*RecentProject, error) {
	path, err := projectsFile()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []*RecentProject{}, nil
		}

		return nil, err
	}

	var projects []*RecentProject

	if err := json.Unmarshal(data, &projects); err != nil {
		return nil, err
	}

	return projects, nil
}
