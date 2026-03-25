package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	t.Run("local env", func(t *testing.T) {
		log, err := New("local")
		assert.NoError(t, err)
		assert.NotNil(t, log)
	})

	t.Run("dev env", func(t *testing.T) {
		log, err := New("dev")
		assert.NoError(t, err)
		assert.NotNil(t, log)
	})

	t.Run("prod env", func(t *testing.T) {
		log, err := New("prod")
		assert.NoError(t, err)
		assert.NotNil(t, log)
	})

	t.Run("unknown env", func(t *testing.T) {
		log, err := New(Env("invalid"))
		assert.Error(t, err)
		assert.Nil(t, log)
		assert.Contains(t, err.Error(), "unknown env")
	})
}
