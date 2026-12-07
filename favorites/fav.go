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
