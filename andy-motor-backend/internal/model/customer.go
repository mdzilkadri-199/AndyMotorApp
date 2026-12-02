package model

import (
	"time"

	"gorm.io/gorm"
)

type Customer struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"type:varchar(100);not null" json:"name"`
	Phone     string         `gorm:"type:varchar(30);not null;uniqueIndex:idx_customers_phone,where:deleted_at IS NULL AND phone <> ''" json:"phone"`
	Address   string         `gorm:"type:text" json:"address"`
	Email     string         `gorm:"type:varchar(100)" json:"email"`
	Vehicles  []Vehicle      `gorm:"foreignKey:CustomerID" json:"-"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
