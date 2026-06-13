package products

import (
	"Ecommerce/utils"
	"fmt"
	"net/http"
	"strconv"
)

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	// 1. Get product ID from path and convert to integer
	productId := r.PathValue("id")
	proId, err := strconv.Atoi(productId)
	if err != nil {
		fmt.Printf("[Handler.DeleteProduct] failed to parse product id '%s' to int: %v\n", productId, err)
		utils.SendData(w, "Give me valid id", http.StatusBadRequest) // HTTP 400
		return
	}

	// 2. Call Repo to delete the product
	err = h.productRepo.Delete(proId)
	if err != nil {
		fmt.Printf("[Handler.DeleteProduct] failed to delete product with id %d: %v\n", proId, err)

		utils.SendData(w, err.Error(), http.StatusNotFound) // HTTP 404
		return
	}

	// 3. Send Success Response
	utils.SendData(w, "Successfully deleted product", http.StatusOK) // HTTP 200
}
