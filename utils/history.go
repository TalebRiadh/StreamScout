package utils

import (
	"encoding/json"
	"os"

	"stream-scout/models"
)

const HistoryFile = "history.json"

func LoadHistory() map[string]int {
	data := make(map[string]int)

	file, err := os.ReadFile(HistoryFile)
	if err != nil {
		return data
	}

	var entries []models.HistoryEntry
	err = json.Unmarshal(file, &entries)
	if err != nil {
		return nil
	}

	for _, e := range entries {
		data[e.Name] = e.Viewers
	}

	return data
}

func SaveHistory(results []models.GameResult) {
	var entries []models.HistoryEntry

	for _, r := range results {
		entries = append(entries, models.HistoryEntry{
			Name:    r.Name,
			Viewers: r.Viewers,
		})
	}

	data, _ := json.MarshalIndent(entries, "", " ")
	err := os.WriteFile(HistoryFile, data, 0644)
	if err != nil {
		return
	}
}
