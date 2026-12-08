// Package favorites : lit et modifie le fichier data/favorites.json.
//
// Le fichier ne contient que les ids des armes en favori, par exemple :
//
//	["moonveil-id", "rivers-of-blood-id"]
//
// Les infos complètes (nom, image…) sont retrouvées à l'affichage grâce à
// l'API (voir logic.ArmesFavorites). Le fichier reste ainsi petit et les
// infos sont toujours à jour.
package favorites

import (
	"encoding/json"
	"os"
)

// Chemin relatif : il part du dossier où on lance `go run .`, c'est-à-dire
// la racine du projet.
const cheminFichier = "data/favorites.json"

// LireFavoris renvoie la liste des ids enregistrés.
// Elle renvoie deux valeurs : la liste, et une erreur (nil si tout va bien).
func LireFavoris() ([]string, error) {
	// 1. Lire tout le fichier (des octets, pas encore une liste Go).
	contenu, err := os.ReadFile(cheminFichier)
	if err != nil {
		return nil, err
	}

	// 2. Décoder le JSON dans une liste de textes.
	var ids []string

	// &ids = l'ADRESSE de ids : Unmarshal remplit directement notre variable.
	err = json.Unmarshal(contenu, &ids)
	if err != nil {
		return nil, err
	}
	// 3. Tout s'est bien passé : on renvoie la liste et « pas d'erreur ».
	return ids, nil
}

// AjouterFavori ajoute un id au fichier, sauf s'il y est déjà.
// Elle ne renvoie qu'une erreur : son travail est de modifier le fichier.
func AjouterFavori(id string) error {
	favoris, err := LireFavoris()
	if err != nil {
		return err
	}
	// Déjà en favori : rien à faire, et ce n'est pas une erreur.
	// `_` ignore la position dans la liste, f prend chaque id tour à tour.
	for _, f := range favoris {
		if f == id {
			return nil
		}
	}
	// append renvoie une NOUVELLE liste avec l'id en plus,
	// d'où le « favoris = » devant.
	favoris = append(favoris, id)
	// Liste Go → JSON (l'inverse de Unmarshal). MarshalIndent ajoute des
	// retours à la ligne et 2 espaces d'indentation : le fichier reste lisible.
	contenu, err := json.MarshalIndent(favoris, "", "  ")
	if err != nil {
		return err
	}

	// WriteFile REMPLACE tout le fichier, ce qui convient : contenu contient
	// la liste complète. 0644 = droits du fichier (lecture/écriture pour le
	// propriétaire, lecture seule pour les autres).
	err = os.WriteFile(cheminFichier, contenu, 0644)
	if err != nil {
		return err
	}
	return nil
}

// RetirerFavori retire un id du fichier.
// Go n'a pas de fonction « retirer un élément » : on construit une
// nouvelle liste en recopiant tout SAUF l'id à retirer.
func RetirerFavori(id string) error {
	favoris, err := LireFavoris()
	if err != nil {
		return err
	}
	// []string{} et pas `var nouveaux []string` : une liste vraiment vide
	// devient [] en JSON, alors qu'une liste nil deviendrait null.
	nouveaux := []string{}

	for _, f := range favoris {
		// on garde tout ce qui est différent de l'id à retirer
		if f != id {
			nouveaux = append(nouveaux, f)
		}
	}

	contenu, err := json.MarshalIndent(nouveaux, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(cheminFichier, contenu, 0644)
	if err != nil {
		return err
	}
	return nil
}
