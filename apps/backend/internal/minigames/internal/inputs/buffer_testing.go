//go:build testing

package inputs

import "slices"

func (b *Buffer[C]) Queue() []C { return slices.Clone(b.queue) }
