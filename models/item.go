package models

type Item struct {
	ID    string  `gorm:"type:uuid;primaryKey" json:"id"`
	Name  string  `gorm:"not null" json:"name"`
	Stock int     `gorm:"not null" json:"stock"`
	Price float64 `gorm:"not null" json:"price"`
}
