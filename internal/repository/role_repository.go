package repository

import (
	"context"
	"github.com/MH-Cognition/mhc-backend-lms-identity-service/internal/domain"
)

type RoleRepository interface {
	FindByName(ctx context.Context,name string) (*domain.Role,error)
	
}