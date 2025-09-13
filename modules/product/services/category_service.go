package services

import (
	"context"

	"github.com/wafi04/backendotomaxv2/modules/product/models"
	"github.com/wafi04/backendotomaxv2/modules/product/repositories"
)

type CategoryService struct {
	repo *repositories.CategoryRepository
}

func NewCategoryService(repo *repositories.CategoryRepository) *CategoryService {
	return &CategoryService{
		repo: repo,
	}
}

func (s *CategoryService) CreateCategory(ctx context.Context, req *models.UpsertCategory) (int, error) {
	return s.repo.Create(ctx, req)
}

func (s *CategoryService) GetCategoryByBrand(ctx context.Context, brand string) (*models.Category, error) {
	return s.repo.GetByBrand(ctx, brand)
}

func (s *CategoryService) GetAllCategories(ctx context.Context, limit, offset int,
	search string,
	isActive bool) ([]models.Category, error) {
	return s.repo.GetAll(ctx, limit, offset, search, isActive)
}

func (s *CategoryService) UpdateCategory(ctx context.Context, id int, req *models.UpsertCategory) error {
	return s.repo.Update(ctx, id, req)
}

func (s *CategoryService) DeleteCategory(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
