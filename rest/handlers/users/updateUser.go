package user

import (
	repoUser "Ecommerce/repo"
	"Ecommerce/utils"
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	userIdStr := r.PathValue("id")
	usrId, err := strconv.Atoi(userIdStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req repoUser.User
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&req)
	if err != nil {
		http.Error(w, "Give me valid json", http.StatusBadRequest)
		return
	}

	req.ID = usrId

	updatedUser, err := h.userRepo.Update(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	utils.SendData(w, updatedUser, http.StatusOK)
}
