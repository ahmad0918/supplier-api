package constants

const (
	APIBasePath = "/api/v1"

	SupplierBaseCountQuery = `
		SELECT COUNT(*) 
		FROM suppliers 
		WHERE 1=1
	`

	SupplierBaseDataQuery = `
		SELECT id, code, name, address, contact, status, created_at, updated_at 
		FROM suppliers 
		WHERE 1=1
	`
	SummaryQuery = `
		SELECT
			(SELECT COUNT(*) FROM suppliers) AS total_suppliers,
			(SELECT COUNT(*) FROM suppliers WHERE created_at >= now() - interval '1 year') AS new_suppliers_last_year,
			(SELECT ROUND(COALESCE(AVG(avg_cost), 0), 1) FROM suppliers) AS avg_cost_per_supplier,
			(SELECT COUNT(*) FROM suppliers WHERE status != 'Active' AND updated_at >= now() - interval '1 year') AS non_active_last_year

	`
)
