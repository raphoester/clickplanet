//go:build testing

package languages

import "slices"

func Tags() []Tag { return slices.Clone(tags) }
