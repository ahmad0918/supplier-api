package service

import (
	"context"

	"supplier-api/internal/dto"
	"supplier-api/internal/entity"
	"supplier-api/internal/repository"
)

type SupplierService interface {
	ListSuppliers(ctx context.Context, filter dto.SupplierFilter) (dto.SupplierListResponse, error)
	GetSummary(ctx context.Context) (dto.SupplierSummaryResponse, error)
}

type supplierServiceImpl struct {
	repo repository.SupplierRepo
}

func NewSupplierService(r repository.SupplierRepo) SupplierService {
	return &supplierServiceImpl{repo: r}
}

func toBrief(s entity.Supplier) dto.SupplierBrief {
	return dto.SupplierBrief{
		ID:      s.ID,
		Code:    s.Code,
		Name:    s.Name,
		Address: s.Address,
		Contact: s.Contact,
		Status:  s.Status,
	}
}

func (s *supplierServiceImpl) ListSuppliers(ctx context.Context, filter dto.SupplierFilter) (dto.SupplierListResponse, error) {
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.Limit == 0 {
		filter.Limit = 20
	}

	rows, total, err := s.repo.GetSuppliers(ctx, filter)
	if err != nil {
		return dto.SupplierListResponse{}, err
	}
	briefs := make([]dto.SupplierBrief, 0, len(rows))
	for _, r := range rows {
		briefs = append(briefs, toBrief(r))
	}
	res := dto.SupplierListResponse{
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalCount: total,
		Data:       briefs,
	}
	return res, nil
}

func (s *supplierServiceImpl) GetSummary(ctx context.Context) (dto.SupplierSummaryResponse, error) {
	return s.repo.GetSummary(ctx)
}
