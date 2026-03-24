package domain

import (
	"context"

	"github.com/google/uuid"
)

var (
	DummyAdminUUID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	DummyUserUUID  = uuid.MustParse("00000000-0000-0000-0000-000000000002")
)

type AuthInfo struct {
	UserID uuid.UUID
	Role   RoleType
}

type authInfoKey struct{}

func ContextWithAuth(ctx context.Context, info AuthInfo) context.Context {
	return context.WithValue(ctx, authInfoKey{}, info)
}

func AuthFromContext(ctx context.Context) (AuthInfo, bool) {
	info, ok := ctx.Value(authInfoKey{}).(AuthInfo)
	return info, ok
}
