package dto

type SavedViewCreateDTO struct {
	Name  string `json:"name" binding:"required,min=1,max=50"`
	Query string `json:"query" binding:"required,max=500"`
}
