package dto

import (
	"time"
	"user-service/internal/models"

	"github.com/google/uuid"
)

type UpdateUserRequest struct {
	FullName    *string `json:"full_name" validate:"omitempty,min=2,max=255"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty"`
	// AvatarURL is optional. We validate it manually in the handler only when a non-empty value is provided
	AvatarURL *string `json:"avatar_url" validate:"omitempty"`
}

type UpdateProfileRequest struct {
	Bio               *string `json:"bio" validate:"omitempty,max=1000"`
	DateOfBirth       *string `json:"date_of_birth" validate:"omitempty"`
	Gender            *string `json:"gender" validate:"omitempty,oneof=male female other prefer_not_to_say"`
	Address           *string `json:"address" validate:"omitempty,max=255"`
	City              *string `json:"city" validate:"omitempty,max=100"`
	State             *string `json:"state" validate:"omitempty,max=100"`
	Country           *string `json:"country" validate:"omitempty,max=100"`
	ZipCode           *string `json:"zip_code" validate:"omitempty,max=20"`
	Website           *string `json:"website" validate:"omitempty,url"`
	YearsOfExperience *int    `json:"years_of_experience" validate:"omitempty,min=0,max=100"`
	Specializations   *string `json:"specializations" validate:"omitempty"`
}

type UpdateSettingsRequest struct {
	EmailNotifications *bool   `json:"email_notifications"`
	PushNotifications  *bool   `json:"push_notifications"`
	SMSNotifications   *bool   `json:"sms_notifications"`
	NewListingAlerts   *bool   `json:"new_listing_alerts"`
	PriceDropAlerts    *bool   `json:"price_drop_alerts"`
	SavedSearchAlerts  *bool   `json:"saved_search_alerts"`
	ProfileVisibility  *string `json:"profile_visibility" validate:"omitempty,oneof=public private"`
	ShowEmail          *bool   `json:"show_email"`
	ShowPhone          *bool   `json:"show_phone"`
	ShowListings       *bool   `json:"show_listings"`
	Theme              *string `json:"theme" validate:"omitempty,oneof=light dark system"`
	Language           *string `json:"language" validate:"omitempty,len=2"`
	Currency           *string `json:"currency" validate:"omitempty,len=3"`
}

type CreateSavedSearchRequest struct {
	Name        string      `json:"name" validate:"required,min=1,max=255"`
	SearchQuery interface{} `json:"search_query" validate:"required"`
}

type UpdateSavedSearchRequest struct {
	Name     *string `json:"name" validate:"omitempty,min=1,max=255"`
	IsActive *bool   `json:"is_active"`
}

type UserResponse struct {
	ID              uuid.UUID            `json:"id"`
	Username        string               `json:"username"`
	Email           string               `json:"email"`
	FullName        string               `json:"full_name"`
	AvatarURL       string               `json:"avatar_url"`
	PhoneNumber     string               `json:"phone_number"`
	UserType        models.UserType      `json:"user_type"`
	IsVerified      bool                 `json:"is_verified"`
	IsPhoneVerified bool                 `json:"is_phone_verified"`
	LicenseNumber   string               `json:"license_number,omitempty"`
	CompanyName     string               `json:"company_name,omitempty"`
	IsVerifiedAgent bool                 `json:"is_verified_agent"`
	CreatedAt       time.Time            `json:"created_at"`
	LastLoginAt     *time.Time           `json:"last_login_at,omitempty"`
	Settings        *models.UserSettings `json:"settings,omitempty"`
	Profile         *models.UserProfile  `json:"profile,omitempty"`
}

type PaginationResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalPages int         `json:"total_pages"`
}
