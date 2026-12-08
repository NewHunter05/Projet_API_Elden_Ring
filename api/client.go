package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

const BaseURL = "https://eldenring.fanapis.com/api"

type Response[T any] struct {
	Success bool `json:"success"`
	Count   int  `json:"count"`
	Total   int  `json:"total"`
	Data    []T  `json:"data"`
}
type Stat struct {
	Name   string `json:"name"`
	Amount int    `json:"amount"`
}
type Scaling struct {
	Name    string `json:"name"`
	Scaling string `json:"scaling"`
}
type Ammos struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Passive     string `json:"passive"`
	AttackPower []Stat `json:"attackPower"`
}
type Armors struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Image       string  `json:"image"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Weight      float64 `json:"weight"`
	DmgNegation []Stat  `json:"dmgNegation"`
	Resistance  []Stat  `json:"resistance"`
}
type AshOfWar struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	Description string `json:"description"`
	Affinity    string `json:"affinity"`
	Skill       string `json:"skill"`
}
type Bosses struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Image        string   `json:"image"`
	Region       string   `json:"region"`
	Description  string   `json:"description"`
	Location     string   `json:"location"`
	Drops        []string `json:"drops"`
	HealthPoints string   `json:"healthPoints"`
}
type ClassesStats struct {
	Level        string `json:"level"`
	Vigor        string `json:"vigor"`
	Mind         string `json:"mind"`
	Endurance    string `json:"endurance"`
	Strength     string `json:"strength"`
	Dexterity    string `json:"dexterity"`
	Intelligence string `json:"intelligence"`
	Faith        string `json:"faith"`
	Arcane       string `json:"arcane"`
}
type Classes struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Image       string       `json:"image"`
	Description string       `json:"description"`
	Stats       ClassesStats `json:"stats"`
}
type Creatures struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Image       string   `json:"image"`
	Description string   `json:"description"`
	Location    string   `json:"location"`
	Drops       []string `json:"drops"`
}
type Incantations struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Image        string `json:"image"`
	Description  string `json:"description"`
	Type         string `json:"type"`
	Cost         int    `json:"cost"`
	Slots        int    `json:"slots"`
	Effects      string `json:"effects"`
	Requirements []Stat `json:"requires"`
}
type Items struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Effect      string `json:"effect"`
}
type Weapons struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	Image              string    `json:"image"`
	Description        string    `json:"description"`
	Category           string    `json:"category"`
	Weight             float64   `json:"weight"`
	Attack             []Stat    `json:"attack"`
	Defence            []Stat    `json:"defence"`
	RequiredAttributes []Stat    `json:"requiredAttributes"`
	ScalesWith         []Scaling `json:"scalesWith"`
}
type Locations struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	Region      string `json:"region"`
	Description string `json:"description"`
}
type NPCs struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Image    string `json:"image"`
	Quote    string `json:"quote"`
	Role     string `json:"role"`
	Location string `json:"location"`
}
type Shields struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	Image              string    `json:"image"`
	Description        string    `json:"description"`
	Category           string    `json:"category"`
	Weight             float64   `json:"weight"`
	Attack             []Stat    `json:"attack"`
	Defence            []Stat    `json:"defence"`
	RequiredAttributes []Stat    `json:"requiredAttributes"`
	ScalesWith         []Scaling `json:"scalesWith"`
}

var client = &http.Client{Timeout: 15 * time.Second}

func get[T any](path string) ([]T, error) {
	res, err := client.Get(BaseURL + path)
	if err != nil {
		return nil, fmt.Errorf("appel API (%s) : %w", path, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API (%s) : statut %d", path, res.StatusCode)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("lecture du corps : %w", err)
	}
	var r Response[T]
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("JSON invalide : %w", err)
	}
	return r.Data, nil
}

func GetBosses(limit int) ([]Bosses, error) {
	return get[Bosses](fmt.Sprintf("/bosses?limit=%d", limit))
}
func GetLocations(limit int) ([]Locations, error) {
	return get[Locations](fmt.Sprintf("/locations?limit=%d", limit))
}
func GetClasses(limit int) ([]Classes, error) {
	return get[Classes](fmt.Sprintf("/classes?limit=%d", limit))
}
func GetAmmos(limit int) ([]Ammos, error) {
	return get[Ammos](fmt.Sprintf("/ammos?limit=%d", limit))
}
func GetArmors(limit int) ([]Armors, error) {
	return get[Armors](fmt.Sprintf("/armors?limit=%d", limit))
}
func GetAshOfWar(limit int) ([]AshOfWar, error) {
	return get[AshOfWar](fmt.Sprintf("/ashes?limit=%d", limit))
}
func GetCreatures(limit int) ([]Creatures, error) {
	return get[Creatures](fmt.Sprintf("/creatures?limit=%d", limit))
}
func GetIncantations(limit int) ([]Incantations, error) {
	return get[Incantations](fmt.Sprintf("/incantations?limit=%d", limit))
}
func GetItems(limit int) ([]Items, error) {
	return get[Items](fmt.Sprintf("/items?limit=%d", limit))
}
func GetNPCs(limit int) ([]NPCs, error) {
	return get[NPCs](fmt.Sprintf("/npcs?limit=%d", limit))
}
func GetShields(limit int) ([]Shields, error) {
	return get[Shields](fmt.Sprintf("/shields?limit=%d", limit))
}
func GetWeapons(limit int) ([]Weapons, error) {
	return get[Weapons](fmt.Sprintf("/weapons?limit=%d", limit))
}

// Catégories interrogeables depuis la barre de recherche.
var Categories = []string{
	"weapons", "shields", "armors", "ashes", "ammos", "bosses",
	"classes", "creatures", "incantations", "items", "locations", "npcs",
}
var (
	mu    sync.Mutex
	cache = map[string][]map[string]any{}
)

// catalog télécharge une catégorie une seule fois, puis la sert depuis le cache.
func catalog(category string) ([]map[string]any, error) {
	mu.Lock()
	defer mu.Unlock()

	if data, ok := cache[category]; ok {
		return data, nil
	}
	data, err := get[map[string]any](fmt.Sprintf("/%s?limit=1000", category))
	if err != nil {
		return nil, err
	}
	cache[category] = data
	return data, nil
}
func Search(category, query string, max int) ([]map[string]any, error) {
	if !slices.Contains(Categories, category) {
		return nil, fmt.Errorf("catégorie inconnue : %s", category)
	}
	all, err := catalog(category)
	if err != nil {
		return nil, err
	}

	q := strings.ToLower(strings.TrimSpace(query))
	results := []map[string]any{}
	for _, item := range all {
		name, _ := item["name"].(string)
		if q == "" || strings.Contains(strings.ToLower(name), q) {
			results = append(results, item)
			if len(results) >= max {
				break
			}
		}
	}
	return results, nil
}
