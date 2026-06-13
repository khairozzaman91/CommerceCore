package products

import (
	repoPro "Ecommerce/repo"
	"Ecommerce/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

func (h *Handler) UpdateProductPUT(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	// 1. Get and parse product ID
	productId := r.PathValue("id")
	proId, err := strconv.Atoi(productId)
	if err != nil {
		fmt.Printf("[Handler.UpdateProductPUT] invalid id format: %s, error: %v\n", productId, err)
		utils.SendError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	// 2. Decode Request Body
	var req repoPro.Product
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&req)
	if err != nil {
		fmt.Printf("[Handler.UpdateProductPUT] failed to decode json for id %d: %v\n", proId, err)
		utils.SendError(w, http.StatusBadRequest, "Invalid JSON input")
		return
	}

	// 3. Set ID and Update
	req.ID = proId
	updatedProduct, err := h.productRepo.Update(req)
	if err != nil {
		fmt.Printf("[Handler.UpdateProductPUT] update failed for id %d: %v\n", proId, err)
		utils.SendError(w, http.StatusNotFound, "Failed to update: Product not found")
		return
	}

	// 4. Success Response
	utils.SendData(w, updatedProduct, http.StatusOK)
}
