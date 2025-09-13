package branchservices

import (
	"context"

	branchmodels "github.com/wafi04/backendotomaxv2/modules/branches/models"
	branchrepository "github.com/wafi04/backendotomaxv2/modules/branches/repositories"
)

type BranchServices struct {
	repo *branchrepository.BranchRepository
}

func NeWBranchServices(repo *branchrepository.BranchRepository) *BranchServices {
	return &BranchServices{
		repo: repo,
	}
}

func (s *BranchServices) CreateBranch(c context.Context, req *branchmodels.CreateBranch) (*branchmodels.Branch, error) {
	return s.repo.Create(c, req)
}

func (s *BranchServices) UpdateBranch(c context.Context, domain string, id int) error {
	return s.repo.Update(c, domain, id)
}
func (s *BranchServices) Delete(c context.Context, id int) error {
	return s.repo.Delete(c, id)
}

func (s *BranchServices) GetAllBranch(c context.Context, limit, offset int, search *string) ([]branchmodels.BranchData, int, error) {
	return s.repo.GetAll(c, limit, offset, search)
}

func (s *BranchServices) GetAllAllowedOrigins(c context.Context) ([]string, error) {
	return s.repo.AllowedOrigins(c)
}
