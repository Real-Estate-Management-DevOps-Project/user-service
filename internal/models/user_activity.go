package models

import (
	"time"

	"github.com/google/uuid"
)

type UserActivity struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	ActivityType string    `gorm:"size:50;not null" json:"activity_type"`
	IPAddress    string    `gorm:"type:inet" json:"ip_address"`
	UserAgent    string    `json:"user_agent"`
	Metadata     string    `gorm:"type:jsonb" json:"metadata,omitempty"`
	CreatedAt    time.Time `json:"created_at"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

func (UserActivity) TableName() string {
	return "user_activities"
}
