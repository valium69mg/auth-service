package dto

type UserIdDTO struct {
	ID string `json:"id"`
}

type UserDTO struct {
	UserIdDTO
	Email     string `json:"email"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

var TimeFormatStr string = "2006-01-02 15:04:05"
