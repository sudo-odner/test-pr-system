package hash

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHash(t *testing.T) {
	password := "secret"
	h, err := Hash(password)
	assert.NoError(t, err)
	assert.NotEmpty(t, h)
	assert.NotEqual(t, password, h)

	assert.True(t, Compare(password, h))
	assert.False(t, Compare("wrong", h))
}
