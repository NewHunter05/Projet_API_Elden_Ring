// Point d'entrée du site DataDex Elden Ring.
//
// Ce fichier ne fait que deux choses :
//  1. dire au serveur quelle fonction (handler) appeler pour chaque adresse ;
//  2. démarrer le serveur sur le port 8080.
//
// Tout le travail des pages se trouve dans le package handlers.
//
// Pour lancer le site : `go run .` à la racine du projet, puis ouvrir
// http://localhost:8080 dans le navigateur.
package main

import (
	"fmt"
	"net/http"

	"elden_ring/handlers"
)

func main() {
	// Fichiers statiques (CSS, images) : toute adresse qui commence par
	// /static/ va chercher le fichier correspondant dans le dossier static/.
	// StripPrefix retire "/static/" de l'adresse avant de chercher le fichier :
	// /static/style.css → static/style.css
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Les routes : "MÉTHODE /chemin" → fonction à appeler.
	// On donne la fonction SANS parenthèses : c'est le serveur qui l'appellera
	// lui-même à chaque visite de l'adresse.
	//
	// {$} = uniquement "/" exactement (sinon "/" attraperait toutes les adresses).
	http.HandleFunc("GET /{$}", handlers.Accueil)
	// Liste des armes, 20 par page : /armes?page=0, /armes?page=1…
	http.HandleFunc("GET /armes", handlers.Armes)
	// Fiche d'une arme. {id} est une partie variable, lue avec r.PathValue("id").
	http.HandleFunc("GET /armes/{id}", handlers.Arme)
	http.HandleFunc("GET /boss/{id}", handlers.Boss)
	// Recherche : le formulaire envoie /recherche?q=texte&type=armes (ou boss).
	http.HandleFunc("GET /recherche", handlers.Recherche)
	http.HandleFunc("GET /favoris", handlers.Favoris)
	// Les boutons favoris envoient un formulaire en POST (ils modifient
	// des données), puis le handler redirige vers la fiche de l'arme.
	http.HandleFunc("POST /favoris/ajouter", handlers.AjouterAuxFavoris)
	http.HandleFunc("POST /favoris/retirer", handlers.RetirerDesFavoris)
	// "/" sans méthode ni {$} attrape toutes les adresses qu'aucune autre
	// route ne prend : c'est notre page 404. Go choisit toujours la route la
	// plus précise, donc l'ordre des lignes n'a pas d'importance.
	http.HandleFunc("/", handlers.PageIntrouvable)

	fmt.Println("Serveur lancé sur http://localhost:8080")
	// ListenAndServe BLOQUE le programme tant que le serveur tourne
	// (on l'arrête avec Ctrl + C). Le code placé après ne s'exécute que si le
	// serveur n'a pas pu démarrer, par exemple si le port 8080 est déjà pris.
	// nil = on utilise les routes déclarées plus haut avec http.HandleFunc.
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println(err)
	}
}
