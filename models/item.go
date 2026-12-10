package models

type Item struct {
	ID    string  `gorm:"type:uuid;primaryKey" json:"id"`
	Name  string  `gorm:"not null" json:"name"`
	Stock int     `gorm:"not null" json:"stock"`
	Price float64 `gorm:"not null" json:"price"`
}

// For swagger documentation

type ItemRequest struct {
	Name  string  `json:"name" example:"Wireless Mouse"`
	Stock int     `json:"stock" example:"30"`
	Price float64 `json:"price" example:"799.50"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"Inventory item not found"`
}
