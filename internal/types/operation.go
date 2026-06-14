package types

import (
	"time"
)

type MoneyOperation struct {
	Model

	// The name of the operation that will be performed.
	Name string `json:"name" gorm:"not null"`

	// An optional description of the operation.
	Description string `json:"description,omitempty"`

	// A status of "committed" means that the operation has been executed and the amount has been deducted from the account,
	// while planned means that the expense is not reflected in the account balance.
	Status string `json:"status" gorm:"not null;check:status IN ('planned', 'committed')"`

	// The monetary amount of the operation. Positive values represent income, while negative values represent expenses.
	Amount int `json:"amount" gorm:"not null"`

	// The date the operation will occur. Used for timeline based
	// tracking, etc.
	Date time.Time `json:"date" gorm:"not null"`
}
