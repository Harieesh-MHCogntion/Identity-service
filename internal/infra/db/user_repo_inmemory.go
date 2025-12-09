package db

import (
	"context"

	"github.com/MH-Cognition/mhc-backend-lms-identity-service/internal/domain"
)

type InMemoryUserRepository struct {
	users []*domain.User
}

func NewUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users: []*domain.User{},
	}
}

func (r *InMemoryUserRepository) CreateUser(ctx context.Context ,user *domain.User) (*domain.User,error){

	r.users = append(r.users,user)

	return user,nil
}