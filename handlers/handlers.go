package handlers

import (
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
