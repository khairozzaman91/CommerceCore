package products

import (
	repoPro "Ecommerce/repo"
	"Ecommerce/utils"
	"encoding/json"
	"fmt"
	"net/http"
)

func (h *Handler) CreateProducts(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req repoPro.Product

	// 1. Decode Request Body
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)
	if err != nil {
		fmt.Printf("[Handler.CreateProducts] failed to decode json body: %v\n", err)
		http.Error(w, "Give me valid json", http.StatusBadRequest)
		return
	}

	
	createProduct, err := h.productRepo.Create(repoPro.Product{
		Title:       req.Title,
		Description: req.Description,
		Image:       req.Image, 
		Price:       req.Price,
	})
	if err != nil {
		fmt.Printf("[Handler.CreateProducts] failed to create product in DB: %v\n", err)
		http.Error(w, "Failed to create product", http.StatusInternalServerError)
		return
	}

	// 3. Send Success Response
	utils.SendData(w, createProduct, http.StatusCreated) // HTTP 201 Created
}
