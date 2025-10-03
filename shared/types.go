package shared

import (
	"time"
)

type OrderData struct {
	OrderID         string    `json:"order_id"`
	CustomerID      string    `json:"customer_id"`
	Email           string    `json:"email"`
	Items           []Item    `json:"items"`
	TotalAmount     float64   `json:"total_amount"`
	PaymentInfo     Payment   `json:"payment_info"`
	ShippingAddress Address   `json:"shipping_address"`
	CreatedAt       time.Time `json:"created_at"`
}

type Item struct {
	ProductID string  `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

type Payment struct {
	PaymentMethod string  `json:"payment_method"`
	CardLastFour  string  `json:"card_last_four"`
	Amount        float64 `json:"amount"`
}

type Address struct {
	Street  string `json:"street"`
	City    string `json:"city"`
	State   string `json:"state"`
	ZipCode string `json:"zip_code"`
	Country string `json:"country"`
}

type OrderResult struct {
	OrderID        string    `json:"order_id"`
	Status         string    `json:"status"`
	TrackingNumber string    `json:"tracking_number,omitempty"`
	ShippingLabel  string    `json:"shipping_label,omitempty"`
	Message        string    `json:"message"`
	ProcessedAt    time.Time `json:"processed_at"`
}

type ValidationResult struct {
	IsValid bool   `json:"is_valid"`
	Message string `json:"message"`
}

type PaymentResult struct {
	Success     bool   `json:"success"`
	Transaction string `json:"transaction_id"`
	Message     string `json:"message"`
}

type InventoryResult struct {
	Reserved  bool     `json:"reserved"`
	Message   string   `json:"message"`
	BackOrder []string `json:"back_order,omitempty"`
}

type Notification struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}
