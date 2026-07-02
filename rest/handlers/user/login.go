package user

import (
	"Ecommerce/dto"
	"Ecommerce/utils"
	"encoding/json"
	"net/http"
)

func (h *userHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request Data", http.StatusBadRequest)
		return
	}

	usr, token, err := h.service.Login(&req)
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	responseData := map[string]interface{}{
		"user":  usr,
		"token": token,
	}

	utils.SendData(w, responseData, http.StatusOK)
}
