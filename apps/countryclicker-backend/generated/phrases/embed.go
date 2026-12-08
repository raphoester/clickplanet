// Package phrases is ClickPlanet's banned chat phrases, copied by 'make phrases'.
package phrases

import (
	_ "embed"
	"strings"
)

//go:embed banned.txt
var banned string

// Banned is the list, in ClickPlanet's order.
func Banned() []string {
	return strings.Split(strings.TrimSuffix(banned, "\n"), "\n")
}
