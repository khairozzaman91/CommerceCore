package product

import (
	"Ecommerce/utils"
	"net/http"
	"strconv"
)

func (h *productHandler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 10

	if pageStr != "" {
		page, _ = strconv.Atoi(pageStr)
	}
	if limitStr != "" {
		limit, _ = strconv.Atoi(limitStr)
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	products, err := h.service.GetAllProducts(page, limit)
	if err != nil {
		http.Error(w, "Failed to fetch products", http.StatusInternalServerError)
		return
	}

	utils.SendData(w, products, http.StatusOK)
}
