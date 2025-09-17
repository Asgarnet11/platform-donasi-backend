package domain

import (
	"encoding/json"
	"time"
)

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Password string `json:"-"`
	Role     string `json:"role"`

	DisplayName       *string `json:"display_name" gorm:"default:null"`
	ProfilePictureURL *string `json:"profile_picture_url" gorm:"default:null"`
	Description       *string `json:"description" gorm:"default:null"`

	BannerImageURL *string         `json:"banner_image_url" gorm:"default:null"`
	SocialLinks    json.RawMessage `json:"social_links" gorm:"type:jsonb;default:null"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
