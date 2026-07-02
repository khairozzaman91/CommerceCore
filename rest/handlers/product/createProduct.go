package product

import (
	"Ecommerce/dto"
	"Ecommerce/utils"
	"encoding/json"
	"net/http"
)

func (h *productHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req dto.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Give me valid json", http.StatusBadRequest)
		return
	}

	product, err := h.service.CreateProduct(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	utils.SendData(w, product, http.StatusCreated)
}
