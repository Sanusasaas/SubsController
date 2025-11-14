package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Subs struct {
	ID          int       `gorm:"primary key;autoIncrement" json:"id"`
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date" gorm:"type:varchar(7)" validate:"required,min=7,max=7"`
	EndDate     *string   `json:"end_date" gorm:"type:varchar(7)" validate:"required,min=7,max=7"`
}


func MigrateSubs(db *gorm.DB) error {
	err := db.AutoMigrate(&Subs{})
	return err
}
