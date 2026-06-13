package user

import (
	"Ecommerce/utils"
	"net/http"
	"strconv"
)

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {

	userIdStr := r.PathValue("id")
	usrId, err := strconv.Atoi(userIdStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	err = h.userRepo.Delete(usrId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	utils.SendData(w, "User successfully deleted", http.StatusOK)
}
