package types

type User struct {
	Model

	Username     string `json:"name" gorm:"not null"`
	PasswordHash []byte `json:"-" gorm:"not null"`
}
