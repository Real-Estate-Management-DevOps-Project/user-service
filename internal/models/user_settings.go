package models

import (
	"time"

	"github.com/google/uuid"
)

type ProfileVisibility string

const (
	VisibilityPublic  ProfileVisibility = "public"
	VisibilityPrivate ProfileVisibility = "private"
)

type UserSettings struct {
	UserID uuid.UUID `gorm:"type:uuid;primary_key" json:"user_id"`

	// Notification preferences
	EmailNotifications bool `gorm:"default:true" json:"email_notifications"`
	PushNotifications  bool `gorm:"default:true" json:"push_notifications"`
	SMSNotifications   bool `gorm:"default:false" json:"sms_notifications"`

	// Real estate specific notifications
	NewListingAlerts  bool `gorm:"default:true" json:"new_listing_alerts"`
	PriceDropAlerts   bool `gorm:"default:true" json:"price_drop_alerts"`
	SavedSearchAlerts bool `gorm:"default:true" json:"saved_search_alerts"`

	// Privacy settings
	ProfileVisibility ProfileVisibility `gorm:"type:varchar(20);default:'public'" json:"profile_visibility"`
	ShowEmail         bool              `gorm:"default:false" json:"show_email"`
	ShowPhone         bool              `gorm:"default:false" json:"show_phone"`
	ShowListings      bool              `gorm:"default:true" json:"show_listings"`

	// App preferences
	Theme    string `gorm:"default:'system'" json:"theme"`
	Language string `gorm:"default:'en'" json:"language"`
	Timezone string `gorm:"default:'UTC'" json:"timezone"`
	Currency string `gorm:"default:'USD'" json:"currency"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (UserSettings) TableName() string {
	return "user_settings"
}
