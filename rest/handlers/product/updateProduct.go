package product

import (
	"Ecommerce/dto"
	"Ecommerce/utils"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func (h *productHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/products/")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	var req dto.UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Give me valid json", http.StatusBadRequest)
		return
	}

	product, err := h.service.UpdateProduct(uint(id), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	utils.SendData(w, product, http.StatusOK)
}
