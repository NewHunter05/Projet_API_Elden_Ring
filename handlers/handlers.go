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
