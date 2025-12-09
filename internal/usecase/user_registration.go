package usecase

import (
	"context"
	"time"
	"github.com/google/uuid"
	"github.com/MH-Cognition/mhc-backend-lms-identity-service/internal/domain"
	"github.com/MH-Cognition/mhc-backend-lms-identity-service/internal/repository"
	
)

type RegisterUserInput struct {
	Email string
	Phone string
	TenantID string
}

type RegisterUserUsecase struct {
	UserRepo repository.UserRepository

}

func (uc *RegisterUserUsecase) Execute(ctx context.Context , in RegisterUserInput) (*domain.User,error){

	user := &domain.User{
		ID: uuid.NewString(),
		CognitoSub: "12345",
		Email: in.Email,
		Phone: in.Phone,
		TenantID: in.TenantID,
		IsActive: true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	createdUser,err := uc.UserRepo.CreateUser(ctx,user)

	if err != nil {
		return nil,err
	}
	return createdUser,nil
}

