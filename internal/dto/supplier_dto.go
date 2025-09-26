package dto

type SupplierFilter struct {
	Page    int    `form:"page" binding:"omitempty,min=1"`
	Limit   int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Name    string `form:"name"`
	Address string `form:"address"`
	Contact string `form:"contact"`
	Status  string `form:"status"`
}

type SupplierListResponse struct {
	Page       int             `json:"page"`
	Limit      int             `json:"limit"`
	TotalCount int             `json:"total_count"`
	Data       []SupplierBrief `json:"data"`
}

type SupplierBrief struct {
	ID      string `json:"id"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Contact string `json:"contact"`
	Status  string `json:"status"`
}
