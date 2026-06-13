package products

import (
	"Ecommerce/utils"
	"fmt"
	"net/http"
	"strconv"
)

func (h *Handler) GetProductById(w http.ResponseWriter, r *http.Request) {
	// 1. Get and parse product ID
	productId := r.PathValue("id")
	proId, err := strconv.Atoi(productId)
	if err != nil {
		fmt.Printf("[Handler.GetProductById] invalid id format: %s, error: %v\n", productId, err)
		utils.SendError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	// 2. Fetch product from repository

	product, err := h.productRepo.Get(proId)
	if err != nil {
		fmt.Printf("[Handler.GetProductById] failed to find product with id %d: %v\n", proId, err)
		utils.SendError(w, http.StatusNotFound, "Product not found")
		return
	}

	// 3. Send Success Response
	utils.SendData(w, product, http.StatusOK)
}
