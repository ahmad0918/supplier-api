package dto

type SupplierSummaryResponse struct {
	TotalSuppliers     int     `json:"total_suppliers" db:"total_suppliers"`
	NewSuppliers       int     `json:"new_suppliers_last_year" db:"new_suppliers_last_year"`
	AvgCostPerSupplier float64 `json:"avg_cost_per_supplier" db:"avg_cost_per_supplier"`
	NonActiveLastYear  int     `json:"non_active_last_year" db:"non_active_last_year"`
}
