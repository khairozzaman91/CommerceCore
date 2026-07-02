package user

import (
	"Ecommerce/dto"
	"Ecommerce/utils"
	"encoding/json"
	"net/http"
)

func (h *userHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req dto.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Give me valid json", http.StatusBadRequest)
		return
	}

	createUser, token, err := h.service.Register(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	responseData := map[string]interface{}{
		"user":  createUser,
		"token": token,
	}

	utils.SendData(w, responseData, http.StatusCreated)
}
