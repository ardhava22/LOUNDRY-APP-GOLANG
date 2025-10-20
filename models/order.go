package models

type Order struct {
	ID           int     `json:"id"`
	CustomerName string  `json:"customer_name"`
	ServiceID    int     `json:"service_id"`
	Quantity     int     `json:"quantity"`
	TotalPrice   float64 `json:"total_price"`
	CreatedAt    string  `json:"created_at"`
}
