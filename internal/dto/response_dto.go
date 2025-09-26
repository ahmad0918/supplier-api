package dto

// APIResponse is a standard response format for all API endpoints
type APIResponse struct {
	Message string      `json:"message"`          // Deskripsi hasil
	Result  interface{} `json:"result,omitempty"` // Data hasil (bisa kosong)
	Error   string      `json:"error,omitempty"`  // Pesan error (jika ada)
}
