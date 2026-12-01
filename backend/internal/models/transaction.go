package models

import "time"

type Transaction struct {
	ID                uint              `gorm:"primaryKey" json:"id"`
	InvoiceNumber     string            `gorm:"size:50;uniqueIndex;not null" json:"invoice_number"`
	UserID            uint              `gorm:"not null;index" json:"user_id"`
	User              *User             `gorm:"foreignKey:UserID" json:"user,omitempty"`
	CustomerName      string            `gorm:"size:100;not null" json:"customer_name"`
	CustomerPhone     string            `gorm:"size:20;not null" json:"customer_phone"`
	ShippingAddress   string            `gorm:"type:text;not null" json:"shipping_address"`
	ShippingMethod    string            `gorm:"size:50;default:'Reguler'" json:"shipping_method"`
	ShippingCost      float64           `gorm:"default:0" json:"shipping_cost"`
	PaymentMethod     string            `gorm:"size:50;not null" json:"payment_method"`
	TotalProductPrice float64           `gorm:"not null" json:"total_product_price"`
	GrandTotal        float64           `gorm:"not null" json:"grand_total"`
	Status            string            `gorm:"size:30;default:'pending'" json:"status"` // pending, processing, shipped, completed, cancelled
	Notes             string            `gorm:"type:text" json:"notes"`
	Items             []TransactionItem `gorm:"foreignKey:TransactionID" json:"items"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

type TransactionItem struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TransactionID uint      `gorm:"not null;index" json:"transaction_id"`
	ProductID     uint      `gorm:"not null;index" json:"product_id"`
	Product       *Product  `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	ProductName   string    `gorm:"size:200;not null" json:"product_name"`
	ProductPrice  float64   `gorm:"not null" json:"product_price"`
	Quantity      int       `gorm:"not null" json:"quantity"`
	Subtotal      float64   `gorm:"not null" json:"subtotal"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
