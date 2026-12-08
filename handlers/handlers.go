package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"sync"
	"time"

	"elden_ring/api"
	"elden_ring/favorites"
	"elden_ring/logic"
)

var tmpl = template.Must(template.ParseGlob("templates/*.html"))

// ---------------------------------------------------------------------------
// Données de l'API, gardées en mémoire pour ne pas la rappeler à chaque page
// ---------------------------------------------------------------------------

const dureeCache = 10 * time.Minute

var (
	mu         sync.Mutex
	armesCache []api.Weapons
	armesDate  time.Time
	bossCache  []api.Bosses
	bossDate   time.Time
)

func toutesLesArmes() ([]api.Weapons, error) {
	mu.Lock()
	defer mu.Unlock()
	if armesCache != nil && time.Since(armesDate) < dureeCache {
		return armesCache, nil
	}
	armes, err := api.GetWeapons(1000)
	if err != nil {
		return nil, err
	}
	armesCache, armesDate = armes, time.Now()
	return armes, nil
}

func tousLesBoss() ([]api.Bosses, error) {
	mu.Lock()
	defer mu.Unlock()
	if bossCache != nil && time.Since(bossDate) < dureeCache {
		return bossCache, nil
	}
	boss, err := api.GetBosses(1000)
	if err != nil {
		return nil, err
	}
	bossCache, bossDate = boss, time.Now()
	return boss, nil
}

// idsFavoris renvoie les favoris ; si le fichier est illisible, on considère
// simplement qu'il n'y en a pas (la page reste utilisable).
func idsFavoris() []string {
	ids, err := favorites.LireFavoris()
	if err != nil {
		fmt.Println("lecture des favoris :", err)
		return []string{}
	}
	return ids
}

// ---------------------------------------------------------------------------
// Pages d'erreur
// ---------------------------------------------------------------------------

func erreur(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	donnees := map[string]any{"Code": code, "Message": message}
	if err := tmpl.ExecuteTemplate(w, "erreur.html", donnees); err != nil {
		fmt.Println(err)
	}
}

func PageIntrouvable(w http.ResponseWriter, r *http.Request) {
	erreur(w, http.StatusNotFound, "Cette page n'existe pas.")
}

func erreurAPI(w http.ResponseWriter, err error) {
	fmt.Println("erreur API :", err)
	erreur(w, http.StatusBadGateway, "Impossible de joindre l'API d'Elden Ring pour le moment. Réessaie dans un instant.")
}

func rendre(w http.ResponseWriter, page string, donnees any) {
	if err := tmpl.ExecuteTemplate(w, page, donnees); err != nil {
		fmt.Println(err)
	}
}

// ---------------------------------------------------------------------------
// Pages
// ---------------------------------------------------------------------------

func Accueil(w http.ResponseWriter, r *http.Request) {
	rendre(w, "accueil.html", nil)
}

// Armes : GET /armes?page=N (les pages commencent à 0)
func Armes(w http.ResponseWriter, r *http.Request) {
	armes, err := toutesLesArmes()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	visibles, nav := logic.Paginer(armes, page, logic.TaillePage)

	rendre(w, "armes.html", map[string]any{
		"Armes":             visibles,
		"Page":              nav.Page,
		"NumeroPage":        nav.Page + 1,
		"NombrePages":       nav.NombrePages,
		"AfficherPrecedent": nav.AfficherPrecedent,
		"PagePrecedente":    nav.PagePrecedente,
		"AfficherSuivant":   nav.AfficherSuivant,
		"PageSuivante":      nav.PageSuivante,
	})
}

// Arme : GET /armes/{id}
func Arme(w http.ResponseWriter, r *http.Request) {
	armes, err := toutesLesArmes()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	id := r.PathValue("id")
	arme, ok := logic.TrouverArme(armes, id)
	if !ok {
		erreur(w, http.StatusNotFound, "Cette arme n'existe pas.")
		return
	}
	rendre(w, "arme.html", map[string]any{
		"Arme":      arme,
		"EstFavori": logic.EstFavori(idsFavoris(), id),
	})
}

// Boss : GET /boss/{id}
func Boss(w http.ResponseWriter, r *http.Request) {
	boss, err := tousLesBoss()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	b, ok := logic.TrouverBoss(boss, r.PathValue("id"))
	if !ok {
		erreur(w, http.StatusNotFound, "Ce boss n'existe pas.")
		return
	}
	rendre(w, "boss.html", map[string]any{"Boss": b})
}

// Recherche : GET /recherche?q=...&type=armes|boss
func Recherche(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	typ := r.URL.Query().Get("type")
	if typ != "boss" {
		typ = "armes"
	}
	donnees := map[string]any{"Recherche": q, "Type": typ}

	if typ == "boss" {
		boss, err := tousLesBoss()
		if err != nil {
			erreurAPI(w, err)
			return
		}
		donnees["Boss"] = logic.RechercherBoss(boss, q)
	} else {
		armes, err := toutesLesArmes()
		if err != nil {
			erreurAPI(w, err)
			return
		}
		donnees["Armes"] = logic.RechercherArmes(armes, q)
	}
	rendre(w, "recherche.html", donnees)
}

// Favoris : GET /favoris
func Favoris(w http.ResponseWriter, r *http.Request) {
	armes, err := toutesLesArmes()
	if err != nil {
		erreurAPI(w, err)
		return
	}
	rendre(w, "favoris.html", map[string]any{
		"Armes": logic.ArmesFavorites(idsFavoris(), armes),
	})
}

// AjouterAuxFavoris : POST /favoris/ajouter
func AjouterAuxFavoris(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		erreur(w, http.StatusBadRequest, "Identifiant manquant.")
		return
	}
	if err := favorites.AjouterFavori(id); err != nil {
		fmt.Println("ajout favori :", err)
		erreur(w, http.StatusInternalServerError, "Impossible d'enregistrer le favori.")
		return
	}
	http.Redirect(w, r, "/armes/"+id, http.StatusSeeOther)
}

// RetirerDesFavoris : POST /favoris/retirer
func RetirerDesFavoris(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		erreur(w, http.StatusBadRequest, "Identifiant manquant.")
		return
	}
	if err := favorites.RetirerFavori(id); err != nil {
		fmt.Println("retrait favori :", err)
		erreur(w, http.StatusInternalServerError, "Impossible de retirer le favori.")
		return
	}
	http.Redirect(w, r, "/armes/"+id, http.StatusSeeOther)
}