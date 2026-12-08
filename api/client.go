// Package api : tout ce qui parle à l'API publique d'Elden Ring
// (https://eldenring.fanapis.com). Les autres packages ne font jamais
// d'appel HTTP eux-mêmes : ils passent par les fonctions Get… d'ici.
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

// Adresse de base : chaque appel y ajoute la catégorie, par ex. /weapons.
const BaseURL = "https://eldenring.fanapis.com/api"

// Response décrit l'« enveloppe » renvoyée par l'API pour une liste :
//
//	{ "success": true, "count": 100, "total": 307, "data": [ … ] }
//
// [T any] veut dire que Data peut contenir n'importe quel type (armes,
// boss…) : on écrit Response[Weapons], Response[Bosses], etc.
type Response[T any] struct {
	Success bool `json:"success"`
	Count   int  `json:"count"`
	Total   int  `json:"total"`
	Data    []T  `json:"data"`
}

// Stat : une statistique nom + valeur, par ex. { "name": "Phy", "amount": 73 }.
// Utilisée pour l'attaque, la défense et les prérequis.
type Stat struct {
	Name   string `json:"name"`
	Amount int    `json:"amount"`
}

// Scaling : évolution d'une arme avec une caractéristique, par ex. { "name": "Str", "scaling": "D" }.
type Scaling struct {
	Name    string `json:"name"`
	Scaling string `json:"scaling"`
}

// ---------------------------------------------------------------------------
// Une struct par catégorie de l'API. Le tag `json:"…"` donne le nom exact
// du champ dans le JSON : json.Unmarshal s'en sert pour remplir la struct.
// Les champs commencent par une majuscule, sinon json et les templates
// ne peuvent pas y accéder.
// ---------------------------------------------------------------------------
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

// Bosses : utilisée par les pages /boss/{id} et la recherche de boss.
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

// Weapons : la collection principale du site.
// Weight est un float64 car les poids ont des décimales (3.5, 6.5…).
// Attack, RequiredAttributes et ScalesWith sont des listes ([]) car l'API
// renvoie plusieurs valeurs (une par type de dégât, par caractéristique…).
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

// Un seul client HTTP pour tout le package. Timeout : si l'API ne répond
// pas au bout de 15 secondes, on abandonne au lieu d'attendre indéfiniment.
var client = &http.Client{Timeout: 15 * time.Second}

// get fait UN appel à l'API et renvoie la liste contenue dans "data".
// Exemple : get[Weapons]("/weapons?limit=100&page=0").
// Elle gère les trois erreurs possibles : API injoignable, code HTTP
// différent de 200, JSON impossible à décoder.
func get[T any](path string) ([]T, error) {
	res, err := client.Get(BaseURL + path)
	if err != nil {
		return nil, fmt.Errorf("appel API (%s) : %w", path, err)
	}
	// defer : le corps de la réponse sera fermé à la fin de la fonction, quoi qu'il arrive.
	defer res.Body.Close()

	// L'API a répondu, mais pas avec 200 (OK) : par ex. 404 ou 500.
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API (%s) : statut %d", path, res.StatusCode)
	}
	// On lit tout le JSON, puis on le décode dans l'enveloppe Response.
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("lecture du corps : %w", err)
	}
	var r Response[T]
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("JSON invalide : %w", err)
	}
	// On ne garde que la liste : success, count et total ne servent pas au site.
	return r.Data, nil
}

// L'API ne renvoie jamais plus de 100 éléments par appel (même avec limit=1000).
// getTout demande donc les pages une par une (page=0, 1, 2…) jusqu'à avoir
// `limit` éléments ou jusqu'à la dernière page.
const parAppel = 100

// Exemple : getTout[Weapons]("/weapons", 1000) fait 4 appels et renvoie 307 armes.
func getTout[T any](chemin string, limit int) ([]T, error) {
	tout := []T{}
	// On continue tant qu'on n'a pas `limit` éléments…
	for page := 0; len(tout) < limit; page++ {
		lot, err := get[T](fmt.Sprintf("%s?limit=%d&page=%d", chemin, parAppel, page))
		if err != nil {
			return nil, err
		}
		tout = append(tout, lot...)
		// …ou jusqu'à recevoir une page incomplète : moins de 100 éléments
		// veut dire qu'il n'y a plus rien après.
		if len(lot) < parAppel {
			break // dernière page atteinte
		}
	}
	// Si on en a trop (ex. limit=150 → 200 reçus), on coupe la liste.
	if len(tout) > limit {
		tout = tout[:limit]
	}
	return tout, nil
}

// ---------------------------------------------------------------------------
// Une fonction par catégorie. `limit` = nombre maximum d'éléments voulus.
// Le site utilise GetWeapons et GetBosses (voir handlers/handlers.go).
// ---------------------------------------------------------------------------
func GetBosses(limit int) ([]Bosses, error) {
	return getTout[Bosses]("/bosses", limit)
}
func GetLocations(limit int) ([]Locations, error) {
	return getTout[Locations]("/locations", limit)
}
func GetClasses(limit int) ([]Classes, error) {
	return getTout[Classes]("/classes", limit)
}
func GetAmmos(limit int) ([]Ammos, error) {
	return getTout[Ammos]("/ammos", limit)
}
func GetArmors(limit int) ([]Armors, error) {
	return getTout[Armors]("/armors", limit)
}
func GetAshOfWar(limit int) ([]AshOfWar, error) {
	return getTout[AshOfWar]("/ashes", limit)
}
func GetCreatures(limit int) ([]Creatures, error) {
	return getTout[Creatures]("/creatures", limit)
}
func GetIncantations(limit int) ([]Incantations, error) {
	return getTout[Incantations]("/incantations", limit)
}
func GetItems(limit int) ([]Items, error) {
	return getTout[Items]("/items", limit)
}
func GetNPCs(limit int) ([]NPCs, error) {
	return getTout[NPCs]("/npcs", limit)
}
func GetShields(limit int) ([]Shields, error) {
	return getTout[Shields]("/shields", limit)
}
func GetWeapons(limit int) ([]Weapons, error) {
	return getTout[Weapons]("/weapons", limit)
}

// Catégories interrogeables depuis la barre de recherche.
// ---------------------------------------------------------------------------
// Recherche générique (toutes catégories). Le site utilise plutôt
// logic.RechercherArmes / RechercherBoss, qui renvoient de vraies structs
// (Weapons, Bosses) : Search renvoie des map[string]any dont les clés sont
// en minuscules ("name"), que les templates ({{.Name}}) ne savent pas lire.
// ---------------------------------------------------------------------------
var Categories = []string{
	"weapons", "shields", "armors", "ashes", "ammos", "bosses",
	"classes", "creatures", "incantations", "items", "locations", "npcs",
}
var (
	// Cache propre à Search, protégé par un mutex (plusieurs requêtes en parallèle).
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
	data, err := getTout[map[string]any]("/"+category, 10000)
	if err != nil {
		return nil, err
	}
	cache[category] = data
	return data, nil
}

// Search renvoie au maximum `max` éléments de la catégorie dont le nom
// contient `query` (sans tenir compte des majuscules).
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
