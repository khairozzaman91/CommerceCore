package products

import (
	"Ecommerce/utils"
	"fmt"
	"net/http"
)

func (h *Handler) DeleteProducts(w http.ResponseWriter, r *http.Request) {

	err := h.productRepo.DeleteAll()
	if err != nil {
		fmt.Printf("[Handler.DeleteProducts] failed to truncate products table: %v\n", err)

		utils.SendError(w, http.StatusInternalServerError, "Failed to delete all products")
		return
	}

	// 2. Success Response
	fmt.Println("[Handler.DeleteProducts] All products have been deleted successfully")
	utils.SendData(w, "Successfully deleted all products", http.StatusOK)
}
