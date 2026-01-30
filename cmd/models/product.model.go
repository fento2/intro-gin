package models

import (
	"time"

	uuid "github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type Product struct {
	Id        uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Name      string         `gorm:"type:varchar(100)" json:"name"`
	Price     int            `gorm:"check:price >= 0 AND price <= 1000000" json:"price"`
	Stock     *int           `gorm:"check:price >= 0 AND price <= 1000000" json:"stock"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}
