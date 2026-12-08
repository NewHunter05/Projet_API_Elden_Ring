// Package logic : la « logique » du site, en Go pur (aucun appel HTTP).
// Recherche, filtres, pagination et favoris : ces fonctions reçoivent des
// listes déjà téléchargées par le package api et les transforment.
// Les fonctions avec [T any] sont génériques : elles marchent pour les
// armes comme pour les boss.
package logic

import (
	"slices"
	"sort"
	"strings"

	"elden_ring/api"
)

// Nombre d'armes affichées par page sur /armes.
const TaillePage = 20

// normaliser met en minuscules et retire les espaces au début et à la fin :
// « Moonveil », « moonveil » et « moonveil » deviennent identiques.
func normaliser(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// ---------------------------------------------------------------------------
// Recherche
// ---------------------------------------------------------------------------

// Rechercher garde les éléments dont le nom contient la requête (insensible à
// la casse). Les noms qui COMMENCENT par la requête passent en premier.
// Une requête vide renvoie tous les éléments.
//
// Fonctionne pour n'importe quel type : on indique comment lire le nom.
//
//	logic.Rechercher(armes, "moon", func(a api.Weapons) string { return a.Name })
func Rechercher[T any](items []T, requete string, nom func(T) string) []T {
	q := normaliser(requete)
	if q == "" {
		return items
	}
	debut := []T{}
	contient := []T{}
	for _, it := range items {
		n := normaliser(nom(it))
		switch {
		case strings.HasPrefix(n, q):
			debut = append(debut, it)
		case strings.Contains(n, q):
			contient = append(contient, it)
		}
	}
	return append(debut, contient...)
}

// RechercherArmes est le raccourci de Rechercher pour les armes.
func RechercherArmes(armes []api.Weapons, requete string) []api.Weapons {
	return Rechercher(armes, requete, func(a api.Weapons) string { return a.Name })
}

// RechercherBoss est le raccourci de Rechercher pour les boss.
func RechercherBoss(boss []api.Bosses, requete string) []api.Bosses {
	return Rechercher(boss, requete, func(b api.Bosses) string { return b.Name })
}

// ---------------------------------------------------------------------------
// Filtres
// ---------------------------------------------------------------------------

// Filtrer garde les éléments pour lesquels garder() renvoie true.
func Filtrer[T any](items []T, garder func(T) bool) []T {
	res := []T{}
	for _, it := range items {
		if garder(it) {
			res = append(res, it)
		}
	}
	return res
}

// FiltrerParCategorie garde les armes d'une catégorie (« Katana », « Dagger »…).
// Une catégorie vide renvoie toutes les armes.
func FiltrerParCategorie(armes []api.Weapons, categorie string) []api.Weapons {
	c := normaliser(categorie)
	if c == "" {
		return armes
	}
	return Filtrer(armes, func(a api.Weapons) bool { return normaliser(a.Category) == c })
}

// CategoriesArmes renvoie la liste triée des catégories présentes,
// sans doublon : pratique pour remplir une liste déroulante de filtre.
func CategoriesArmes(armes []api.Weapons) []string {
	vues := map[string]bool{}
	res := []string{}
	for _, a := range armes {
		if a.Category != "" && !vues[a.Category] {
			vues[a.Category] = true
			res = append(res, a.Category)
		}
	}
	sort.Strings(res)
	return res
}

// ---------------------------------------------------------------------------
// Pagination
// ---------------------------------------------------------------------------

// Pagination contient les valeurs attendues par templates/armes.html.
// Les pages commencent à 0, comme dans le template.
type Pagination struct {
	Page              int
	NombrePages       int
	AfficherPrecedent bool
	PagePrecedente    int
	AfficherSuivant   bool
	PageSuivante      int
}

// Paginer découpe items en pages de `taille` éléments et renvoie la page
// demandée (numérotée à partir de 0) avec les infos de navigation.
// Un numéro de page hors limites est ramené à la première ou dernière page,
// et une taille <= 0 utilise TaillePage.
func Paginer[T any](items []T, page, taille int) ([]T, Pagination) {
	if taille <= 0 {
		taille = TaillePage
	}
	nbPages := (len(items) + taille - 1) / taille
	if nbPages == 0 {
		nbPages = 1
	}
	if page < 0 {
		page = 0
	}
	if page > nbPages-1 {
		page = nbPages - 1
	}

	debut := page * taille
	fin := min(debut+taille, len(items))

	return items[debut:fin], Pagination{
		Page:              page,
		NombrePages:       nbPages,
		AfficherPrecedent: page > 0,
		PagePrecedente:    page - 1,
		AfficherSuivant:   page < nbPages-1,
		PageSuivante:      page + 1,
	}
}

// ---------------------------------------------------------------------------
// Recherche par identifiant et favoris
// ---------------------------------------------------------------------------

// TrouverArme renvoie l'arme portant cet identifiant.
func TrouverArme(armes []api.Weapons, id string) (api.Weapons, bool) {
	i := slices.IndexFunc(armes, func(a api.Weapons) bool { return a.ID == id })
	if i < 0 {
		return api.Weapons{}, false
	}
	return armes[i], true
}

// TrouverBoss renvoie le boss portant cet identifiant.
func TrouverBoss(boss []api.Bosses, id string) (api.Bosses, bool) {
	i := slices.IndexFunc(boss, func(b api.Bosses) bool { return b.ID == id })
	if i < 0 {
		return api.Bosses{}, false
	}
	return boss[i], true
}

// EstFavori indique si l'identifiant est dans la liste des favoris
// (valeur .EstFavori de templates/arme.html).
func EstFavori(ids []string, id string) bool {
	return slices.Contains(ids, id)
}

// ArmesFavorites transforme la liste d'identifiants du fichier JSON en armes
// complètes, dans l'ordre des favoris. Un identifiant qui n'existe plus dans
// l'API est ignoré au lieu de faire planter la page.
func ArmesFavorites(ids []string, armes []api.Weapons) []api.Weapons {
	parID := make(map[string]api.Weapons, len(armes))
	for _, a := range armes {
		parID[a.ID] = a
	}
	res := []api.Weapons{}
	for _, id := range ids {
		if a, ok := parID[id]; ok {
			res = append(res, a)
		}
	}
	return res
}
