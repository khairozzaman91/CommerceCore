package products

import (
	repoPro "Ecommerce/repo"
	"Ecommerce/utils"
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) UpdateProductsPatch(w http.ResponseWriter, r *http.Request) {

	productId := r.PathValue("id")
	proId, err := strconv.Atoi(productId)
	if err != nil {
		utils.SendData(w, "Give me valid id", 400)
		return
	}

	var newProduct repoPro.Product

	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&newProduct)
	if err != nil {
		http.Error(w, "Please give me valid json", 400)
		return
	}

	newProduct.ID = proId

	updatedProduct, err := h.productRepo.UpdatePatch(newProduct)
	if err != nil {
		utils.SendData(w, "Failed to patch product", 500)
		return
	}

	utils.SendData(w, updatedProduct, 200)
}
