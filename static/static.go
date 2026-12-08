// Package static : le dossier static/ contient le CSS du site (style.css).
//
// Le site sert ces fichiers avec http.FileServer (voir main.go). La variable
// Files ci-dessous (embed.FS = fichiers intégrés dans le programme compilé)
// n'est pas utilisée pour l'instant : sans directive //go:embed au-dessus,
// elle reste vide.
package static

import "embed"

var Files embed.FS
