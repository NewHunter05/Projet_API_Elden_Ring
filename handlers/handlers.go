package handlers

import (
	"elden_ring/favorites"
	"fmt"
	"html/template"
	"net/http"
)

var tmpl = template.Must(template.ParseGlob("templates/*.html"))

func Accueil(w http.ResponseWriter, r *http.Request) {
	err := tmpl.ExecuteTemplate(w, "accueil.html", nil)
	if err != nil {
		fmt.Println(err)
	}
}

func PageIntrouvable(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	donnees := map[string]any{
		"Code":    404,
		"Message": "Cette page n'existe pas.",
	}
	err := tmpl.ExecuteTemplate(w, "erreur.html", donnees)
	if err != nil {
		fmt.Println(err)
	}
}

func AjouterAuxFavoris(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		http.Error(w, "id manquant", http.StatusBadRequest)
		return
	}
	err := favorites.AjouterFavori(id)
	if err != nil {
		http.Error(w, "impossible d'enregistrer le favori", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/armes/"+id, http.StatusSeeOther)
}

func RetirerDesFavoris(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		http.Error(w, "id manquant", http.StatusBadRequest)
		return
	}
	err := favorites.RetirerFavori(id)
	if err != nil {
		http.Error(w, "impossible de retirer le favori", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/armes/"+id, http.StatusSeeOther)
}
