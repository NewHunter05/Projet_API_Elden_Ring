package favorites

import (
	"encoding/json"
	"os"
)

const cheminFichier = "data/favorites.json"

func LireFavoris() ([]string, error) {
	contenu, err := os.ReadFile(cheminFichier)
	if err != nil {
		return nil, err
	}

	var ids []string

	err = json.Unmarshal(contenu, &ids)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func AjouterFavori(id string) error {
	favoris, err := LireFavoris()
	if err != nil {
		return err
	}
	for _, f := range favoris {
		if f == id {
			return nil
		}
	}
	favoris = append(favoris, id)
	contenu, err := json.MarshalIndent(favoris, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(cheminFichier, contenu, 0644)
	if err != nil {
		return err
	}
	return nil
}

func RetirerFavori(id string) error {
	favoris, err := LireFavoris()
	if err != nil {
		return err
	}
	nouveaux := []string{}

	for _, f := range favoris {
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
