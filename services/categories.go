package services

import (
	"encoding/json"
	"log"
	"os"
	"strings"
	"sync"
)

var (
	gameCategories   map[string]string
	categoriesMu     sync.RWMutex
	categoriesLoaded bool
)

func LoadCategories(path string) {
	categoriesMu.Lock()
	defer categoriesMu.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Categories file not found (%s), continuing without categories", path)
		gameCategories = make(map[string]string)
		categoriesLoaded = true
		return
	}

	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		log.Printf("Failed to parse categories: %v", err)
		gameCategories = make(map[string]string)
		categoriesLoaded = true
		return
	}

	gameCategories = make(map[string]string, len(m))
	for name, cat := range m {
		gameCategories[strings.ToLower(name)] = cat
	}

	categoriesLoaded = true
	log.Printf("Loaded %d game categories", len(m))
}

func GetGenres(gameName string) []string {
	categoriesMu.RLock()
	if !categoriesLoaded {
		categoriesMu.RUnlock()
		return nil
	}

	key := strings.ToLower(gameName)
	if cat, ok := gameCategories[key]; ok {
		categoriesMu.RUnlock()
		return splitCategory(cat)
	}
	categoriesMu.RUnlock()

	genres := fetchGenresFromIGDB(gameName)
	if len(genres) > 0 {
		categoriesMu.Lock()
		gameCategories[key] = strings.Join(genres, ", ")
		categoriesMu.Unlock()
	}

	return genres
}

func enrichCategories(games []string) {
	categoriesMu.RLock()
	var missing []string
	for _, name := range games {
		if _, ok := gameCategories[strings.ToLower(name)]; !ok {
			missing = append(missing, name)
		}
	}
	categoriesMu.RUnlock()

	for _, name := range missing {
		genres := fetchGenresFromIGDB(name)
		if len(genres) > 0 {
			categoriesMu.Lock()
			gameCategories[strings.ToLower(name)] = strings.Join(genres, ", ")
			categoriesMu.Unlock()
		}
	}
}

func splitCategory(cat string) []string {
	if cat == "" {
		return nil
	}
	parts := strings.Split(cat, ", ")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}
