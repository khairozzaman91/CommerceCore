package products

import (
	"Ecommerce/utils"
	"fmt"
	"net/http"
)

func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {
	// 1. Fetch all products from repository
	products, err := h.productRepo.List()
	if err != nil {
		fmt.Printf("[Handler.GetProducts] failed to fetch product list: %v\n", err)
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch products")
		return
	}

	// 2. Send Success Response
	utils.SendData(w, products, http.StatusOK)
}