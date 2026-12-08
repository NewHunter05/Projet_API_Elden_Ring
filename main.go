package main

import (
	"fmt"
	"net/http"

	"elden_ring/handlers"
)

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// ← ICI : la route de la page d'accueil
	http.HandleFunc("GET /{$}", handlers.Accueil)
	http.HandleFunc("/", handlers.PageIntrouvable)
	http.HandleFunc("POST /favoris/ajouter", handlers.AjouterAuxFavoris)
	http.HandleFunc("POST /favoris/retirer", handlers.RetirerDesFavoris)

	fmt.Println("Serveur lancé sur http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
}
