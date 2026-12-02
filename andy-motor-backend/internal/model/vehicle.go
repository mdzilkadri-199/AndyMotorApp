package model

import (
	"time"

	"gorm.io/gorm"
)

type Vehicle struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	CustomerID  uint           `gorm:"not null;index" json:"customer_id"`
	Customer    *Customer      `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	PlateNumber string         `gorm:"type:varchar(20);not null;uniqueIndex:idx_vehicles_plate,where:deleted_at IS NULL" json:"plate_number"`
	Brand       string         `gorm:"type:varchar(50);not null" json:"brand"`
	Type        string         `gorm:"type:varchar(50);not null" json:"type"`
	Year        int            `json:"year"`
	Color       string         `gorm:"type:varchar(30)" json:"color"`
	Mileage     int            `gorm:"not null;default:0" json:"mileage"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
