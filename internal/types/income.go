package types

type IncomeSource struct {
	Model

	Name string `json:"name" gorm:"not null"`
	Type string `json:"type" gorm:"not null;check:type IN ('salary', 'hourly')"`
}
