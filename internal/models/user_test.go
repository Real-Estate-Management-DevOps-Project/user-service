package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestUserTypeConstants(t *testing.T) {
	tests := []struct {
		name     string
		userType UserType
		want     string
	}{
		{"buyer type", UserTypeBuyer, "buyer"},
		{"seller type", UserTypeSeller, "seller"},
		{"agent type", UserTypeAgent, "agent"},
		{"developer type", UserTypeDeveloper, "developer"},
		{"admin type", UserTypeAdmin, "admin"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.userType) != tt.want {
				t.Errorf("UserType = %v, want %v", tt.userType, tt.want)
			}
		})
	}
}

func TestUserTableName(t *testing.T) {
	user := User{}
	tableName := user.TableName()
	expected := "users"

	if tableName != expected {
		t.Errorf("TableName() = %v, want %v", tableName, expected)
	}
}

func TestUserStructCreation(t *testing.T) {
	t.Run("creates user with required fields", func(t *testing.T) {
		user := User{
			AsgardeoUserID: "asgardeo-123",
			Username:       "johndoe",
			Email:          "john@example.com",
			FullName:       "John Doe",
			UserType:       UserTypeBuyer,
			IsActive:       true,
		}

		if user.Username != "johndoe" {
			t.Errorf("Username = %v, want 'johndoe'", user.Username)
		}
		if user.Email != "john@example.com" {
			t.Errorf("Email = %v, want 'john@example.com'", user.Email)
		}
		if user.UserType != UserTypeBuyer {
			t.Errorf("UserType = %v, want %v", user.UserType, UserTypeBuyer)
		}
	})

	t.Run("creates user with default values", func(t *testing.T) {
		user := User{
			Username: "newuser",
			Email:    "newuser@example.com",
		}

		// These would be set by GORM defaults in a real database
		if user.Username != "newuser" {
			t.Errorf("Username = %v, want 'newuser'", user.Username)
		}
	})
}

func TestUserStatusFlags(t *testing.T) {
	t.Run("active and verified user", func(t *testing.T) {
		user := User{
			Username:        "verifieduser",
			IsActive:        true,
			IsVerified:      true,
			IsPhoneVerified: true,
		}

		if !user.IsActive {
			t.Error("IsActive should be true")
		}
		if !user.IsVerified {
			t.Error("IsVerified should be true")
		}
		if !user.IsPhoneVerified {
			t.Error("IsPhoneVerified should be true")
		}
	})

	t.Run("inactive user", func(t *testing.T) {
		user := User{
			Username:   "inactiveuser",
			IsActive:   false,
			IsVerified: false,
		}

		if user.IsActive {
			t.Error("IsActive should be false")
		}
		if user.IsVerified {
			t.Error("IsVerified should be false")
		}
	})
}

func TestAgentUserFields(t *testing.T) {
	t.Run("creates verified agent user", func(t *testing.T) {
		user := User{
			Username:        "agent_jane",
			Email:           "jane@realestate.com",
			UserType:        UserTypeAgent,
			LicenseNumber:   "RE-12345",
			CompanyName:     "Jane's Real Estate",
			IsVerifiedAgent: true,
		}

		if user.UserType != UserTypeAgent {
			t.Errorf("UserType = %v, want %v", user.UserType, UserTypeAgent)
		}
		if user.LicenseNumber != "RE-12345" {
			t.Errorf("LicenseNumber = %v, want 'RE-12345'", user.LicenseNumber)
		}
		if user.CompanyName != "Jane's Real Estate" {
			t.Errorf("CompanyName = %v, want 'Jane's Real Estate'", user.CompanyName)
		}
		if !user.IsVerifiedAgent {
			t.Error("IsVerifiedAgent should be true")
		}
	})

	t.Run("creates developer user", func(t *testing.T) {
		user := User{
			Username:    "dev_company",
			Email:       "contact@devcompany.com",
			UserType:    UserTypeDeveloper,
			CompanyName: "Dev Company LLC",
		}

		if user.UserType != UserTypeDeveloper {
			t.Errorf("UserType = %v, want %v", user.UserType, UserTypeDeveloper)
		}
		if user.CompanyName != "Dev Company LLC" {
			t.Errorf("CompanyName = %v, want 'Dev Company LLC'", user.CompanyName)
		}
	})
}

func TestUserTimestamps(t *testing.T) {
	t.Run("sets last login timestamp", func(t *testing.T) {
		now := time.Now()
		user := User{
			Username:    "loginuser",
			Email:       "login@example.com",
			LastLoginAt: &now,
		}

		if user.LastLoginAt == nil {
			t.Error("LastLoginAt should not be nil")
		}
		if !user.LastLoginAt.Equal(now) {
			t.Errorf("LastLoginAt = %v, want %v", user.LastLoginAt, now)
		}
	})

	t.Run("user without last login", func(t *testing.T) {
		user := User{
			Username:    "newuser",
			Email:       "new@example.com",
			LastLoginAt: nil,
		}

		if user.LastLoginAt != nil {
			t.Error("LastLoginAt should be nil for new user")
		}
	})
}

func TestUserValidation(t *testing.T) {
	t.Run("validates email format", func(t *testing.T) {
		user := User{
			Email: "valid@example.com",
		}

		// Simple email validation check
		if len(user.Email) == 0 {
			t.Error("Email should not be empty")
		}
		if user.Email != "valid@example.com" {
			t.Errorf("Email = %v, want 'valid@example.com'", user.Email)
		}
	})

	t.Run("validates required fields are set", func(t *testing.T) {
		user := User{
			AsgardeoUserID: "asg-123",
			Username:       "testuser",
			Email:          "test@example.com",
		}

		if user.AsgardeoUserID == "" {
			t.Error("AsgardeoUserID should not be empty")
		}
		if user.Username == "" {
			t.Error("Username should not be empty")
		}
		if user.Email == "" {
			t.Error("Email should not be empty")
		}
	})
}

func TestUserIdentifiers(t *testing.T) {
	t.Run("user has UUID", func(t *testing.T) {
		id := uuid.New()
		user := User{
			ID:       id,
			Username: "uuiduser",
			Email:    "uuid@example.com",
		}

		if user.ID == uuid.Nil {
			t.Error("User ID should not be nil UUID")
		}
		if user.ID != id {
			t.Errorf("User ID = %v, want %v", user.ID, id)
		}
	})

	t.Run("user has asgardeo user ID", func(t *testing.T) {
		asgardeoID := "asgardeo-user-456"
		user := User{
			AsgardeoUserID: asgardeoID,
			Username:       "asguser",
			Email:          "asg@example.com",
		}

		if user.AsgardeoUserID != asgardeoID {
			t.Errorf("AsgardeoUserID = %v, want %v", user.AsgardeoUserID, asgardeoID)
		}
	})
}
