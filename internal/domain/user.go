package domain

import "time"

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Password string `json:"-"`
	Role     string `json:"role"`

	DisplayName       *string `json:"display_name" gorm:"default:null"`
	ProfilePictureURL *string `json:"profile_picture_url" gorm:"default:null"`
	Description       *string `json:"description" gorm:"default:null"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
