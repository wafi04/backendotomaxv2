package paymentservice

import (
	"context"

	paymentmodules "github.com/wafi04/backendotomaxv2/modules/payment/modules"
	paymentrepositories "github.com/wafi04/backendotomaxv2/modules/payment/repositories"
)

type PaymentServices struct {
	repo *paymentrepositories.PaymentRepositories
}

func NewPaymentServices(repo *paymentrepositories.PaymentRepositories) *PaymentServices {
	return &PaymentServices{
		repo: repo,
	}
}

func (service *PaymentServices) Create(c context.Context, data paymentmodules.CreateMethodData) error {
	return service.repo.Create(c, &data)
}

func (service *PaymentServices) GetAll(c context.Context, skip, limit int, search, filterType string, active string) ([]paymentmodules.MethodData, int, error) {
	return service.repo.GetAll(c, skip, limit, search, filterType, active)

}

func (service *PaymentServices) GetAllGroupedByType(c context.Context, roleId int) ([]paymentrepositories.MethodGroupResponse, error) {
	return service.repo.GetAllGroupedByType(c, roleId)

}

func (service *PaymentServices) Update(c context.Context, id int, data paymentmodules.UpdateMethodData) error {
	return service.repo.Update(c, id, &data)
}

func (service *PaymentServices) Delete(c context.Context, id int) error {
	return service.repo.Delete(c, id)
}
