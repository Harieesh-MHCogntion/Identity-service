package main

import (
	"log"
	"net/http"

	"github.com/MH-Cognition/mhc-backend-lms-identity-service/internal/infra/db"
	"github.com/MH-Cognition/mhc-backend-lms-identity-service/internal/transport/httpapi"
	"github.com/MH-Cognition/mhc-backend-lms-identity-service/internal/usecase"
)

func main() {

	//initialize repository in memory or postgresdb
	userRepo := db.NewUserRepository()

	//initialize use case

	registerUC := &usecase.RegisterUserUsecase{
		UserRepo: userRepo,
	}
	// initialize handler
	userHandler := httpapi.NewUserHandler(registerUC)

	//initialize router

	r := httpapi.NewRouter(userHandler)

	log.Println("🚀 Server running on :8080")
	http.ListenAndServe(":8080", r)

}
