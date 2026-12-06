package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Inventory struct {
	ID           int64           `json:"id"`
	UserID       int64           `json:"user_id"`
	Name         string          `json:"name"`
	Quantity     int64           `json:"quantity" db:",default"`
	CurrentPrice numeric.Decimal `json:"current_price" db:",default"`
	Cost         numeric.Decimal `json:"cost"`
	URL          string          `json:"url"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (Inventory) TableName() string {
	return "inventory"
}
