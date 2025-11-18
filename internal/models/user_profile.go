package models

import (
	"time"

	"github.com/google/uuid"
)

type UserProfile struct {
	UserID uuid.UUID `gorm:"type:uuid;primary_key" json:"user_id"`

	// Personal info
	Bio         string     `gorm:"type:text" json:"bio"`
	DateOfBirth *time.Time `json:"date_of_birth,omitempty"`
	Gender      string     `gorm:"size:20" json:"gender,omitempty"`

	// Location
	Address   string   `json:"address,omitempty"`
	City      string   `json:"city,omitempty"`
	State     string   `json:"state,omitempty"`
	Country   string   `json:"country,omitempty"`
	ZipCode   string   `json:"zip_code,omitempty"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`

	// Professional info (for agents/developers)
	YearsOfExperience int    `json:"years_of_experience,omitempty"`
	Specializations   string `gorm:"type:text" json:"specializations,omitempty"` // JSON array stored as text
	Website           string `json:"website,omitempty"`
	SocialLinks       string `gorm:"type:jsonb" json:"social_links,omitempty"`

	// Business hours (for agents)
	BusinessHours string `gorm:"type:jsonb" json:"business_hours,omitempty"`

	// Statistics
	TotalListings int     `gorm:"default:0" json:"total_listings"`
	TotalSales    int     `gorm:"default:0" json:"total_sales"`
	TotalViews    int     `gorm:"default:0" json:"total_views"`
	Rating        float64 `gorm:"default:0" json:"rating"`
	ReviewCount   int     `gorm:"default:0" json:"review_count"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (UserProfile) TableName() string {
	return "user_profiles"
}
