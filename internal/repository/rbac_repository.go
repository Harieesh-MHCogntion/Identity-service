package repository

import (
	"context"
	"github.com/MH-Cognition/mhc-backend-lms-identity-service/internal/domain"

)

type RBACRepository interface {
	GetUserRoles(ctx context.Context,userID string) ([]*domain.Role,error)
	GetRolePermissions(ctx context.Context,roleID string) ([]*domain.Permission,error)
	AssignRoleToUser(ctx context.Context,userID string,roleID string) ([]*domain.UserRole,error)
}