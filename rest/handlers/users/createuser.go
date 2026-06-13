package user

import (
	repo "Ecommerce/repo" // 🛠️ ফিক্স ১: আমাদের নতুন রেপো প্যাকেজ ইমপোর্ট করা হলো
	"Ecommerce/utils"
	"encoding/json"
	"net/http"
)

type ReqUserCreate struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	IsShopOwner bool   `json:"is_shop_owner"`
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {

	defer r.Body.Close()

	var req ReqUserCreate

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)
	if err != nil {
		http.Error(w, "Give me valid json", http.StatusBadRequest)
		return
	}

	createUser, err := h.userRepo.Create(repo.User{
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Email:       req.Email,
		Password:    req.Password,
		IsShopOwner: req.IsShopOwner,
	})

	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	utils.SendData(w, createUser, http.StatusCreated)
}
