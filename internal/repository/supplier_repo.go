package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	"supplier-api/internal/constants"
	"supplier-api/internal/dto"
	"supplier-api/internal/entity"
)

type SupplierRepo interface {
	GetSuppliers(ctx context.Context, filter dto.SupplierFilter) (data []entity.Supplier, total int, err error)
	GetSummary(ctx context.Context) (dto.SupplierSummaryResponse, error)
}

type supplierRepoImpl struct {
	db *sqlx.DB
}

func NewSupplierRepo(db *sqlx.DB) SupplierRepo {
	return &supplierRepoImpl{db: db}
}

func buildWhereAndArgs(filter dto.SupplierFilter) (string, []interface{}) {
	var whereParts []string
	var args []interface{}
	// Note: will apply case-insensitive search using lower(column) LIKE lower('%value%')
	if filter.Name != "" {
		args = append(args, "%"+strings.ToLower(filter.Name)+"%")
		whereParts = append(whereParts, "AND lower(name) LIKE $"+fmt.Sprint(len(args)))
	}
	if filter.Address != "" {
		args = append(args, "%"+strings.ToLower(filter.Address)+"%")
		whereParts = append(whereParts, "AND lower(address) LIKE $"+fmt.Sprint(len(args)))
	}
	if filter.Contact != "" {
		args = append(args, "%"+strings.ToLower(filter.Contact)+"%")
		whereParts = append(whereParts, "AND lower(contact) LIKE $"+fmt.Sprint(len(args)))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		whereParts = append(whereParts, "AND status = $"+fmt.Sprint(len(args)))
	}
	whereClause := ""
	if len(whereParts) > 0 {
		whereClause = " " + strings.Join(whereParts, " ")
	}
	return whereClause, args
}

func (r *supplierRepoImpl) GetSuppliers(ctx context.Context, filter dto.SupplierFilter) ([]entity.Supplier, int, error) {
	// defaults
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	offset := (filter.Page - 1) * filter.Limit

	// build dynamic where clause
	whereClause, args := buildWhereAndArgs(filter)

	// total count query
	countQuery := constants.SupplierBaseCountQuery + whereClause
	var total int
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, err
	}

	// data query
	dataQuery := constants.SupplierBaseDataQuery + whereClause + " ORDER BY name LIMIT $%d OFFSET $%d"
	limitPos := len(args) + 1
	offsetPos := len(args) + 2
	dataQuery = fmt.Sprintf(dataQuery, limitPos, offsetPos)

	args = append(args, filter.Limit, offset)

	var rows []entity.Supplier
	if err := r.db.SelectContext(ctx, &rows, dataQuery, args...); err != nil {
		return nil, 0, err
	}

	return rows, total, nil
}

func (r *supplierRepoImpl) GetSummary(ctx context.Context) (dto.SupplierSummaryResponse, error) {
	var resp dto.SupplierSummaryResponse
	query := constants.SummaryQuery
	// single row
	if err := r.db.GetContext(ctx, &resp, query); err != nil {
		return resp, err
	}
	return resp, nil
}
