package main

import (
	"fmt"
	"net/http"

	"elden_ring/handlers"
)

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("GET /{$}", handlers.Accueil)
	http.HandleFunc("GET /armes", handlers.Armes)
	http.HandleFunc("GET /armes/{id}", handlers.Arme)
	http.HandleFunc("GET /boss/{id}", handlers.Boss)
	http.HandleFunc("GET /recherche", handlers.Recherche)
	http.HandleFunc("GET /favoris", handlers.Favoris)
	http.HandleFunc("POST /favoris/ajouter", handlers.AjouterAuxFavoris)
	http.HandleFunc("POST /favoris/retirer", handlers.RetirerDesFavoris)
	http.HandleFunc("/", handlers.PageIntrouvable)

	fmt.Println("Serveur lancé sur http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println(err)
	}
}