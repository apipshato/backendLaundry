package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents an admin or customer account in the system.
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `json:"name"`
	Email     string         `gorm:"unique" json:"email"`
	Password  string         `gorm:"column:password_hash" json:"-"`
	Role      string         `json:"role"` // admin, customer
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}
