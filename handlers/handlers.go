// Package handlers : une fonction par page du site.
//
// Un handler a toujours la même forme :
//
//	func NomDeLaPage(w http.ResponseWriter, r *http.Request)
//	- r contient la requête du navigateur (adresse, paramètres, formulaire) ;
//	- w sert à écrire la réponse (la page HTML, un code d'erreur…).
//
// Chaque handler suit le même schéma :
//  1. récupérer les données (API, favoris) ;
//  2. les préparer avec le package logic (pagination, recherche…) ;
//  3. remplir un template HTML avec ces données.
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

// Tous les templates du dossier templates/ sont chargés UNE seule fois, au
// démarrage. Comme ils sont chargés ensemble, chaque page peut utiliser les
// morceaux communs ("header", "footer", "carte-arme"…).
// template.Must fait planter le programme dès le démarrage si un template
// contient une erreur : on la voit tout de suite au lieu de la découvrir
// en ouvrant la page.
var tmpl = template.Must(template.ParseGlob("templates/*.html"))

// ---------------------------------------------------------------------------
// Données de l'API, gardées en mémoire pour ne pas la rappeler à chaque page
// ---------------------------------------------------------------------------

// Cache : télécharger les 307 armes demande 4 appels à l'API, ce qui prend
// une ou deux secondes. On garde donc les données en mémoire et on ne
// rappelle l'API que si elles ont plus de 10 minutes.
const dureeCache = 10 * time.Minute

var (
	// mu (un "mutex") empêche deux visiteurs de remplir le cache en même temps :
	// le serveur traite plusieurs requêtes en parallèle.
	mu sync.Mutex
	// les armes gardées en mémoire, et l'heure à laquelle on les a téléchargées
	armesCache []api.Weapons
	armesDate  time.Time
	// pareil pour les boss
	bossCache []api.Bosses
	bossDate  time.Time
)

// toutesLesArmes renvoie la liste complète des armes : depuis le cache
// s'il est encore frais, sinon en appelant l'API.
func toutesLesArmes() ([]api.Weapons, error) {
	// On verrouille au début et on déverrouille automatiquement à la fin
	// de la fonction grâce à defer.
	mu.Lock()
	defer mu.Unlock()
	// Le cache existe et a moins de 10 minutes : on le renvoie directement.
	if armesCache != nil && time.Since(armesDate) < dureeCache {
		return armesCache, nil
	}
	// Sinon on télécharge tout. 1000 = "le maximum" : getTout (dans api/)
	// s'arrête tout seul à la dernière page, donc on reçoit les 307 armes.
	armes, err := api.GetWeapons(1000)
	if err != nil {
		return nil, err
	}
	// On mémorise les armes et l'heure du téléchargement.
	armesCache, armesDate = armes, time.Now()
	return armes, nil
}

// tousLesBoss fonctionne exactement comme toutesLesArmes, pour les boss.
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

// erreur affiche la page "Vous êtes mort" avec un code HTTP et un message.
// WriteHeader doit être appelé AVANT d'écrire la page : sinon le serveur
// envoie automatiquement le code 200 (OK).
func erreur(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	donnees := map[string]any{"Code": code, "Message": message}
	if err := tmpl.ExecuteTemplate(w, "erreur.html", donnees); err != nil {
		fmt.Println(err)
	}
}

// PageIntrouvable : route "/", appelée pour toute adresse inconnue (404).
func PageIntrouvable(w http.ResponseWriter, r *http.Request) {
	erreur(w, http.StatusNotFound, "Cette page n'existe pas.")
}

// erreurAPI : l'API d'Elden Ring ne répond pas ou renvoie une erreur.
// Le détail technique va dans le terminal, l'utilisateur voit un message
// clair. 502 (Bad Gateway) = "le serveur dont on dépend a un problème".
func erreurAPI(w http.ResponseWriter, err error) {
	fmt.Println("erreur API :", err)
	erreur(w, http.StatusBadGateway, "Impossible de joindre l'API d'Elden Ring pour le moment. Réessaie dans un instant.")
}

// rendre remplit un template avec des données et l'envoie au navigateur.
// Une erreur ici vient en général d'un champ qui n'existe pas dans les
// données : elle est affichée dans le terminal.
func rendre(w http.ResponseWriter, page string, donnees any) {
	if err := tmpl.ExecuteTemplate(w, page, donnees); err != nil {
		fmt.Println(err)
	}
}

// ---------------------------------------------------------------------------
// Pages
// ---------------------------------------------------------------------------

// Accueil : GET / — la page d'accueil n'a besoin d'aucune donnée (nil).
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
	// On lit ?page=N dans l'adresse. Atoi convertit le texte en nombre.
	// Si "page" est absent ou invalide, Atoi renvoie 0 : on affiche alors la
	// première page (on ignore l'erreur avec _ volontairement).
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	// Paginer découpe la liste : `visibles` contient les 20 armes de la
	// page demandée, `nav` les infos pour les boutons Précédent / Suivant.
	visibles, nav := logic.Paginer(armes, page, logic.TaillePage)

	// Une map associe un nom à une valeur : dans le template, {{.Armes}}
	// va chercher la valeur rangée sous le nom "Armes".
	rendre(w, "armes.html", map[string]any{
		"Armes": visibles,
		"Page":  nav.Page,
		// pour l'affichage : « Page 1 » plutôt que « Page 0 »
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
	// r.PathValue lit la partie variable {id} de la route "GET /armes/{id}".
	id := r.PathValue("id")
	// TrouverArme renvoie l'arme et ok = true si elle existe.
	// Si ok vaut false, l'id ne correspond à aucune arme : page 404.
	arme, ok := logic.TrouverArme(armes, id)
	if !ok {
		erreur(w, http.StatusNotFound, "Cette arme n'existe pas.")
		return
	}
	rendre(w, "arme.html", map[string]any{
		"Arme": arme,
		// EstFavori décide quel bouton afficher : « Ajouter » ou « Retirer ».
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
	// Même principe que pour une arme.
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
	// Tout ce qui n'est pas "boss" est traité comme "armes" : un paramètre
	// absent ou bidouillé dans l'adresse ne fait pas planter la page.
	if typ != "boss" {
		typ = "armes"
	}
	// On renvoie aussi le texte et le type au template, pour que le
	// formulaire reste rempli avec la recherche qui vient d'être faite.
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
		// Le fichier JSON ne contient que des ids : ArmesFavorites retrouve
		// l'arme complète (nom, image…) correspondant à chacun.
		"Armes": logic.ArmesFavorites(idsFavoris(), armes),
	})
}

// AjouterAuxFavoris : POST /favoris/ajouter
func AjouterAuxFavoris(w http.ResponseWriter, r *http.Request) {
	// r.FormValue lit le champ caché name="id" envoyé par le bouton du
	// formulaire (voir templates/arme.html). Il vaut "" s'il est absent.
	id := r.FormValue("id")
	if id == "" {
		erreur(w, http.StatusBadRequest, "Identifiant manquant.")
		return
	}
	// `if err := …; err != nil` : on appelle la fonction et on teste son
	// erreur sur la même ligne. C'est un raccourci pour :
	//   err := favorites.AjouterFavori(id)
	//   if err != nil { … }
	if err := favorites.AjouterFavori(id); err != nil {
		fmt.Println("ajout favori :", err)
		erreur(w, http.StatusInternalServerError, "Impossible d'enregistrer le favori.")
		return
	}
	// Après un POST, on redirige toujours vers une page en GET : sinon un
	// F5 renverrait le formulaire une deuxième fois. 303 (See Other) dit au
	// navigateur d'aller sur la fiche de l'arme.
	http.Redirect(w, r, "/armes/"+id, http.StatusSeeOther)
}

// RetirerDesFavoris : POST /favoris/retirer
func RetirerDesFavoris(w http.ResponseWriter, r *http.Request) {
	// Même fonctionnement que AjouterAuxFavoris.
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
