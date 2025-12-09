package repository

import (
	"context"
	"github.com/MH-Cognition/mhc-backend-lms-identity-service/internal/domain"
)

type UserRepository interface {
	CreateUser(ctx context.Context,u *domain.User) (*domain.User,error)
	// FindByCognitoSub(ctx context.Context,sub string) (*domain.User,error)
	// FindByEmail(ctx context.Context,email string) (*domain.User,error)
}







