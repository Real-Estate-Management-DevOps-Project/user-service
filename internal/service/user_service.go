package service

import (
	"encoding/json"
	"errors"
	"math"
	"time"
	"user-service/internal/dto"
	"user-service/internal/models"
	"user-service/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetOrCreateUser(claims *dto.UserClaims) (*models.User, error) {
	// Try to find existing user
	user, err := s.repo.FindByAsgardeoID(claims.Sub)
	if err == nil {
		// Update last login
		_ = s.repo.UpdateLastLogin(user.ID)
		return user, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Create new user
	newUser := &models.User{
		AsgardeoUserID: claims.Sub,
		Email:          claims.Email,
		Username:       claims.Username,
		FullName:       claims.Name,
		IsActive:       true,
		UserType:       models.UserTypeBuyer,
	}

	if err := s.repo.Create(newUser); err != nil {
		return nil, err
	}

	// Create default settings
	settings := &models.UserSettings{
		UserID:             newUser.ID,
		EmailNotifications: true,
		PushNotifications:  true,
		SMSNotifications:   false,
		NewListingAlerts:   true,
		PriceDropAlerts:    true,
		SavedSearchAlerts:  true,
		ProfileVisibility:  "public",
		ShowEmail:          false,
		ShowPhone:          false,
		ShowListings:       true,
		Theme:              "system",
		Language:           "en",
		Timezone:           "UTC",
		Currency:           "USD",
	}
	if err := s.repo.UpdateSettings(settings); err != nil {
		return nil, err
	}

	// Create empty profile
	profile := &models.UserProfile{
		UserID:        newUser.ID,
		SocialLinks:   "{}",
		BusinessHours: "{}",
	}
	if err := s.repo.UpdateProfile(profile); err != nil {
		return nil, err
	}

	// Reload user with relations
	return s.repo.FindByID(newUser.ID)
}

func (s *UserService) GetUserByID(id uuid.UUID) (*models.User, error) {
	return s.repo.FindByID(id)
}

func (s *UserService) GetUserByUsername(username string) (*models.User, error) {
	return s.repo.FindByUsername(username)
}

func (s *UserService) UpdateUser(id uuid.UUID, req *dto.UpdateUserRequest) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.FullName != nil {
		user.FullName = *req.FullName
	}
	if req.PhoneNumber != nil {
		user.PhoneNumber = *req.PhoneNumber
	}
	if req.AvatarURL != nil {
		user.AvatarURL = *req.AvatarURL
	}

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return s.repo.FindByID(user.ID)
}

func (s *UserService) UpdateProfile(userID uuid.UUID, req *dto.UpdateProfileRequest) (*models.UserProfile, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	profile := user.Profile
	if profile == nil {
		profile = &models.UserProfile{UserID: userID}
	}

	if req.Bio != nil {
		profile.Bio = *req.Bio
	}
	if req.DateOfBirth != nil {
		dob, _ := time.Parse("2006-01-02", *req.DateOfBirth)
		profile.DateOfBirth = &dob
	}
	if req.Gender != nil {
		profile.Gender = *req.Gender
	}
	if req.Address != nil {
		profile.Address = *req.Address
	}
	if req.City != nil {
		profile.City = *req.City
	}
	if req.State != nil {
		profile.State = *req.State
	}
	if req.Country != nil {
		profile.Country = *req.Country
	}
	if req.ZipCode != nil {
		profile.ZipCode = *req.ZipCode
	}
	if req.Website != nil {
		profile.Website = *req.Website
	}
	if req.YearsOfExperience != nil {
		profile.YearsOfExperience = *req.YearsOfExperience
	}
	if req.Specializations != nil {
		profile.Specializations = *req.Specializations
	}

	if err := s.repo.UpdateProfile(profile); err != nil {
		return nil, err
	}

	return profile, nil
}

func (s *UserService) UpdateSettings(userID uuid.UUID, req *dto.UpdateSettingsRequest) (*models.UserSettings, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	settings := user.Settings
	if settings == nil {
		settings = &models.UserSettings{UserID: userID}
	}

	if req.EmailNotifications != nil {
		settings.EmailNotifications = *req.EmailNotifications
	}
	if req.PushNotifications != nil {
		settings.PushNotifications = *req.PushNotifications
	}
	if req.SMSNotifications != nil {
		settings.SMSNotifications = *req.SMSNotifications
	}
	if req.NewListingAlerts != nil {
		settings.NewListingAlerts = *req.NewListingAlerts
	}
	if req.PriceDropAlerts != nil {
		settings.PriceDropAlerts = *req.PriceDropAlerts
	}
	if req.SavedSearchAlerts != nil {
		settings.SavedSearchAlerts = *req.SavedSearchAlerts
	}
	if req.ShowEmail != nil {
		settings.ShowEmail = *req.ShowEmail
	}
	if req.ShowPhone != nil {
		settings.ShowPhone = *req.ShowPhone
	}
	if req.ShowListings != nil {
		settings.ShowListings = *req.ShowListings
	}
	if req.ProfileVisibility != nil {
		settings.ProfileVisibility = models.ProfileVisibility(*req.ProfileVisibility)
	}
	if req.Theme != nil {
		settings.Theme = *req.Theme
	}
	if req.Language != nil {
		settings.Language = *req.Language
	}
	if req.Currency != nil {
		settings.Currency = *req.Currency
	}

	if err := s.repo.UpdateSettings(settings); err != nil {
		return nil, err
	}

	return settings, nil
}

func (s *UserService) SearchUsers(query string, userType string, page, limit int) (*dto.PaginationResponse, error) {
	offset := (page - 1) * limit
	users, total, err := s.repo.Search(query, userType, limit, offset)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.PaginationResponse{
		Data:       users,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *UserService) GetSavedSearches(userID uuid.UUID) ([]models.SavedSearch, error) {
	return s.repo.GetSavedSearches(userID)
}

func (s *UserService) CreateSavedSearch(userID uuid.UUID, req *dto.CreateSavedSearchRequest) (*models.SavedSearch, error) {
	queryJSON, _ := json.Marshal(req.SearchQuery)

	search := &models.SavedSearch{
		UserID:      userID,
		Name:        req.Name,
		SearchQuery: string(queryJSON),
		IsActive:    true,
	}

	if err := s.repo.CreateSavedSearch(search); err != nil {
		return nil, err
	}

	return search, nil
}

func (s *UserService) UpdateSavedSearch(searchID, userID uuid.UUID, req *dto.UpdateSavedSearchRequest) (*models.SavedSearch, error) {
	search, err := s.repo.FindSavedSearchByID(searchID, userID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		search.Name = *req.Name
	}
	if req.IsActive != nil {
		search.IsActive = *req.IsActive
	}

	if err := s.repo.UpdateSavedSearch(search); err != nil {
		return nil, err
	}

	return search, nil
}

func (s *UserService) DeleteSavedSearch(searchID, userID uuid.UUID) error {
	return s.repo.DeleteSavedSearch(searchID, userID)
}

func (s *UserService) LogActivity(userID uuid.UUID, activityType, ipAddress, userAgent string, metadata interface{}) error {
	metaJSON, _ := json.Marshal(metadata)

	activity := &models.UserActivity{
		UserID:       userID,
		ActivityType: activityType,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Metadata:     string(metaJSON),
	}

	return s.repo.CreateActivity(activity)
}

func (s *UserService) GetUserActivities(userID uuid.UUID, page, limit int) (*dto.PaginationResponse, error) {
	offset := (page - 1) * limit
	activities, total, err := s.repo.GetActivities(userID, limit, offset)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.PaginationResponse{
		Data:       activities,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *UserService) GetStatistics() (map[string]interface{}, error) {
	buyerCount, _ := s.repo.CountByUserType(models.UserTypeBuyer)
	sellerCount, _ := s.repo.CountByUserType(models.UserTypeSeller)
	agentCount, _ := s.repo.CountByUserType(models.UserTypeAgent)
	developerCount, _ := s.repo.CountByUserType(models.UserTypeDeveloper)

	return map[string]interface{}{
		"total_buyers":     buyerCount,
		"total_sellers":    sellerCount,
		"total_agents":     agentCount,
		"total_developers": developerCount,
		"total_users":      buyerCount + sellerCount + agentCount + developerCount,
	}, nil
}
