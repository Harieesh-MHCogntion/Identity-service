package httpapi

import (
	"encoding/json"
	"net/http"
	"github.com/MH-Cognition/mhc-backend-lms-identity-service/internal/usecase"
)

type UserHandler struct {
	RegisterUserUC *usecase.RegisterUserUsecase
}

func NewUserHandler(registerUserUC *usecase.RegisterUserUsecase) *UserHandler {
	return &UserHandler{
		RegisterUserUC: registerUserUC,
	}
}

func (h *UserHandler) RegisterUser(w http.ResponseWriter,r *http.Request){
	var input usecase.RegisterUserInput

	//Decode request body
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w,"Invalid Input: " + err.Error(), http.StatusBadRequest)
		return
	}

	user,err := h.RegisterUserUC.Execute(r.Context(),input)
	if err != nil{
		http.Error(w,err.Error(),http.StatusBadRequest)
	}

	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}