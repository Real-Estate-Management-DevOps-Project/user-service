package repository

import (
	"time"
	"user-service/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByAsgardeoID(asgardeoID string) (*models.User, error) {
	var user models.User
	err := r.db.Preload("Settings").Preload("Profile").
		Where("asgardeo_user_id = ?", asgardeoID).
		First(&user).Error
	return &user, err
}

func (r *UserRepository) GetUserByID(id string) (*models.User, error) {
	var user models.User
	err := r.db.Where("id = ?", id).First(&user).Error
	return &user, err
}

func (r *UserRepository) FindByID(id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.Preload("Settings").Preload("Profile").
		First(&user, id).Error
	return &user, err
}

func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.db.Preload("Profile").
		Where("username = ? AND is_active = ?", username, true).
		First(&user).Error
	return &user, err
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *UserRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) Update(user *models.User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.User{}, id).Error
}

func (r *UserRepository) UpdateLastLogin(id uuid.UUID) error {
	now := time.Now()
	return r.db.Model(&models.User{}).Where("id = ?", id).
		Update("last_login_at", now).Error
}

func (r *UserRepository) Search(query string, userType string, limit, offset int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	db := r.db.Model(&models.User{}).Where("is_active = ?", true)

	if query != "" {
		searchPattern := "%" + query + "%"
		db = db.Where("username ILIKE ? OR full_name ILIKE ? OR email ILIKE ?",
			searchPattern, searchPattern, searchPattern)
	}

	if userType != "" {
		db = db.Where("user_type = ?", userType)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Preload("Profile").Limit(limit).Offset(offset).Find(&users).Error
	return users, total, err
}

func (r *UserRepository) UpdateSettings(settings *models.UserSettings) error {
	return r.db.Save(settings).Error
}

func (r *UserRepository) UpdateProfile(profile *models.UserProfile) error {
	return r.db.Save(profile).Error
}

func (r *UserRepository) CreateActivity(activity *models.UserActivity) error {
	return r.db.Create(activity).Error
}

func (r *UserRepository) GetActivities(userID uuid.UUID, limit, offset int) ([]models.UserActivity, int64, error) {
	var activities []models.UserActivity
	var total int64

	db := r.db.Model(&models.UserActivity{}).Where("user_id = ?", userID)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&activities).Error
	return activities, total, err
}

func (r *UserRepository) GetSavedSearches(userID uuid.UUID) ([]models.SavedSearch, error) {
	var searches []models.SavedSearch
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&searches).Error
	return searches, err
}

func (r *UserRepository) FindSavedSearchByID(id, userID uuid.UUID) (*models.SavedSearch, error) {
	var search models.SavedSearch
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&search).Error
	return &search, err
}

func (r *UserRepository) CreateSavedSearch(search *models.SavedSearch) error {
	return r.db.Create(search).Error
}

func (r *UserRepository) UpdateSavedSearch(search *models.SavedSearch) error {
	return r.db.Save(search).Error
}

func (r *UserRepository) DeleteSavedSearch(id, userID uuid.UUID) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.SavedSearch{}).Error
}

func (r *UserRepository) CountByUserType(userType models.UserType) (int64, error) {
	var count int64
	err := r.db.Model(&models.User{}).Where("user_type = ? AND is_active = ?", userType, true).Count(&count).Error
	return count, err
}
