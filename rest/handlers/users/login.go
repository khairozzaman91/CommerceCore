package user

import (
	"Ecommerce/utils"
	"encoding/json"
	"net/http"
)

type RegLogin struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {

	defer r.Body.Close()

	var regLogin RegLogin

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&regLogin)
	if err != nil {
		http.Error(w, "Invalid Request Data", http.StatusBadRequest)
		return
	}

	usr, err := h.userRepo.Find(regLogin.Email, regLogin.Password)
	if err != nil {

		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	accessToken, err := utils.CreateJwt(h.cnf.JwtSecertKey, utils.Payload{
		Sub:       usr.ID,
		FirstName: usr.FirstName,
		LastName:  usr.LastName,
		Email:     usr.Email,
	})

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	utils.SendData(w, accessToken, 200)
}
