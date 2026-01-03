package models

type Task struct {
	ID          string `gorm:"primaryKey" json:"id"`
	Title       string `json:"title" validate:"required,min=1,max=100"`
	Description string `json:"description" validate:"max=500"`
	Status      string `json:"status" validate:"oneof=todo in_progress done"`
}
