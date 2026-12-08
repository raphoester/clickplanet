package cpcolls_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpcolls"
)

func TestAddSetUnitesTwoSets(t *testing.T) {
	set := cpcolls.NewSet(1, 2)

	set.AddSet(cpcolls.NewSet(2, 3))

	assert.True(t, set.Contains(1))
	assert.True(t, set.Contains(3))
	assert.False(t, set.Contains(4))
}

func TestANilSetReadsAsEmpty(t *testing.T) {
	var set *cpcolls.Set[string]

	assert.False(t, set.Contains("a"))
}
