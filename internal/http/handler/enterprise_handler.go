package handler

import (
	"encoding/json"
	"net/http"

	"go-api/internal/domain/enterprise"
	"go-api/internal/http/dto"
	"go-api/internal/infra/security"
	"go-api/internal/repository"
)

func CreateEnterprise(w http.ResponseWriter,R *http.Request){
	var req dto.CreateEnterpriseRequest
	json.NewDecoder(R.Body).Decode(&req)

	
	repo := repository.NewEnterpriseRepository()
	hashedPassword, err := security.HashPassword(req.Password)
	if(err != nil){
		http.Error(w, "Error al cifrar la password", http.StatusInternalServerError)
	}
	e := enterprise.Enterprise{
		Email: req.Email,
		Password: hashedPassword,
		ActiveMembership: true,
	}
	if err := repo.Create(&e); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	res := dto.EnterpriseResponse{
		ID: e.ID,
		Email: e.Email,
		ActiveMembership: e.ActiveMembership,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}

func GetAllEnterprises(w http.ResponseWriter, r *http.Request){
	repo := repository.NewEnterpriseRepository()
	enterprises, err := repo.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res := []dto.EnterpriseResponse{}
	for _, e := range enterprises {
		res = append(res, dto.EnterpriseResponse{
			ID: e.ID,
			Email: e.Email,
			ActiveMembership: e.ActiveMembership,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	repo := repository.NewEnterpriseRepository()

	e, err := repo.FindByEmail(req.Email)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	if !security.CheckPassword(req.Password, e.Password) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := security.GenerateToken(
		e.ID,
		e.Email,
		e.ActiveMembership,
	)
	if err != nil {
		http.Error(w, "error generating token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"token": token,
	})
}
