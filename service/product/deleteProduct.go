package service

func (s *productService) DeleteProduct(id uint) error {
	return s.repo.Delete(id)
}
