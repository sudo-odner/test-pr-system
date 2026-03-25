package domain

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestAuthContext(t *testing.T) {
	ctx := context.Background()
	info := AuthInfo{
		UserID: uuid.New(),
		Role:   UserType,
	}

	ctx = ContextWithAuth(ctx, info)
	res, ok := AuthFromContext(ctx)

	assert.True(t, ok)
	assert.Equal(t, info, res)
}

func TestAuthFromContext_Empty(t *testing.T) {
	ctx := context.Background()
	res, ok := AuthFromContext(ctx)

	assert.False(t, ok)
	assert.Empty(t, res)
}
