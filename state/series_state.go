package state

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func seriesDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gopost", "series"), nil
}

func SaveSeries(s *Series) error {
	dir, err := seriesDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	path := filepath.Join(dir, s.ID+".json")
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func LoadAllSeries() ([]*Series, error) {
	dir, err := seriesDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // no series yet
		}
		return nil, err
	}

	var series []*Series
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var s Series
		if err := json.Unmarshal(data, &s); err != nil {
			continue
		}
		series = append(series, &s)
	}

	return series, nil
}
