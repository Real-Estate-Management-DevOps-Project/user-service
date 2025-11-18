package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserType string

const (
	UserTypeBuyer     UserType = "buyer"
	UserTypeSeller    UserType = "seller"
	UserTypeAgent     UserType = "agent"
	UserTypeDeveloper UserType = "developer"
	UserTypeAdmin     UserType = "admin"
)

type User struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	AsgardeoUserID string    `gorm:"uniqueIndex;not null" json:"asgardeo_user_id"`
	Username       string    `gorm:"uniqueIndex;not null" json:"username"`
	Email          string    `gorm:"uniqueIndex;not null" json:"email"`
	FullName       string    `gorm:"size:255" json:"full_name"`
	AvatarURL      string    `json:"avatar_url"`
	PhoneNumber    string    `gorm:"size:20" json:"phone_number"`

	// User type for real estate system
	UserType UserType `gorm:"type:varchar(20);default:'buyer'" json:"user_type"`

	// Status flags
	IsActive        bool `gorm:"default:true" json:"is_active"`
	IsVerified      bool `gorm:"default:false" json:"is_verified"`
	IsPhoneVerified bool `gorm:"default:false" json:"is_phone_verified"`

	// Agent/Developer specific
	LicenseNumber   string `gorm:"size:100" json:"license_number,omitempty"`
	CompanyName     string `gorm:"size:255" json:"company_name,omitempty"`
	IsVerifiedAgent bool   `gorm:"default:false" json:"is_verified_agent"`

	// Timestamps
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	LastLoginAt *time.Time     `json:"last_login_at,omitempty"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Settings *UserSettings `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"settings,omitempty"`
	Profile  *UserProfile  `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"profile,omitempty"`
}

func (User) TableName() string {
	return "users"
}
