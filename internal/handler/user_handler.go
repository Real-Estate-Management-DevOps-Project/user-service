package handler

import (
	"net/url"
	"strconv"
	"user-service/internal/dto"
	"user-service/internal/middleware"
	"user-service/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserHandler struct {
	service   *service.UserService
	validator *validator.Validate
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{
		service:   service,
		validator: validator.New(),
	}
}

// GetMe - Get current authenticated user
func (h *UserHandler) GetMe(c *fiber.Ctx) error {
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	// Log activity
	// Log activity
	go func(ip, ua string) {
		_ = h.service.LogActivity(user.ID, "profile_view", ip, ua, nil)
	}(c.IP(), c.Get("User-Agent"))

	return c.JSON(fiber.Map{
		"success": true,
		"data":    user,
	})
}

// UpdateMe - Update current user profile
func (h *UserHandler) UpdateMe(c *fiber.Ctx) error {
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	var req dto.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate avatar URL only if provided and non-empty
	if req.AvatarURL != nil && *req.AvatarURL != "" {
		if _, err := url.ParseRequestURI(*req.AvatarURL); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid avatar_url: must be a valid URL",
			})
		}
	}

	if err := h.validator.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	updatedUser, err := h.service.UpdateUser(user.ID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update user",
		})
	}

	go func(ip, ua string) {
		_ = h.service.LogActivity(user.ID, "profile_update", ip, ua, req)
	}(c.IP(), c.Get("User-Agent"))

	return c.JSON(fiber.Map{
		"success": true,
		"data":    updatedUser,
		"message": "Profile updated successfully",
	})
}

func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
	}
	user, err := h.service.GetUserByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
	}
	return c.JSON(fiber.Map{"data": user})
}

// GetProfile - Get current user's detailed profile
func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    user.Profile,
	})
}

// UpdateProfile - Update detailed profile information
func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	var req dto.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	profile, err := h.service.UpdateProfile(user.ID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update profile",
		})
	}

	go func(ip, ua string) {
		_ = h.service.LogActivity(user.ID, "profile_details_update", ip, ua, req)
	}(c.IP(), c.Get("User-Agent"))

	return c.JSON(fiber.Map{
		"success": true,
		"data":    profile,
		"message": "Profile updated successfully",
	})
}

// GetSettings - Get user settings
func (h *UserHandler) GetSettings(c *fiber.Ctx) error {
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    user.Settings,
	})
}

// UpdateSettings - Update user settings
func (h *UserHandler) UpdateSettings(c *fiber.Ctx) error {
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	var req dto.UpdateSettingsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	settings, err := h.service.UpdateSettings(user.ID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update settings",
		})
	}

	go func(ip, ua string) {
		_ = h.service.LogActivity(user.ID, "settings_update", ip, ua, req)
	}(c.IP(), c.Get("User-Agent"))

	return c.JSON(fiber.Map{
		"success": true,
		"data":    settings,
		"message": "Settings updated successfully",
	})
}

// SearchUsers - Search for users
func (h *UserHandler) SearchUsers(c *fiber.Ctx) error {
	query := c.Query("q", "")
	userType := c.Query("type", "")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	result, err := h.service.SearchUsers(query, userType, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to search users",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}

// GetUserByUsername - Get public user profile by username
func (h *UserHandler) GetUserByUsername(c *fiber.Ctx) error {
	username := c.Params("username")

	user, err := h.service.GetUserByUsername(username)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	// Return public profile only
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"id":                user.ID,
			"username":          user.Username,
			"full_name":         user.FullName,
			"avatar_url":        user.AvatarURL,
			"user_type":         user.UserType,
			"is_verified_agent": user.IsVerifiedAgent,
			"company_name":      user.CompanyName,
			"created_at":        user.CreatedAt,
			"profile":           user.Profile,
		},
	})
}

// GetSavedSearches - Get user's saved searches
func (h *UserHandler) GetSavedSearches(c *fiber.Ctx) error {
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	searches, err := h.service.GetSavedSearches(user.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get saved searches",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    searches,
	})
}

// CreateSavedSearch - Create a new saved search
func (h *UserHandler) CreateSavedSearch(c *fiber.Ctx) error {
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	var req dto.CreateSavedSearchRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	search, err := h.service.CreateSavedSearch(user.ID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create saved search",
		})
	}

	go func(ip, ua string) {
		_ = h.service.LogActivity(user.ID, "saved_search_created", ip, ua, req)
	}(c.IP(), c.Get("User-Agent"))

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    search,
		"message": "Saved search created successfully",
	})
}

// UpdateSavedSearch - Update a saved search
func (h *UserHandler) UpdateSavedSearch(c *fiber.Ctx) error {
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	searchID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid search ID",
		})
	}

	var req dto.UpdateSavedSearchRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	search, err := h.service.UpdateSavedSearch(searchID, user.ID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update saved search",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    search,
		"message": "Saved search updated successfully",
	})
}

// DeleteSavedSearch - Delete a saved search
func (h *UserHandler) DeleteSavedSearch(c *fiber.Ctx) error {
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	searchID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid search ID",
		})
	}

	if err := h.service.DeleteSavedSearch(searchID, user.ID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete saved search",
		})
	}

	go func(ip, ua string) {
		_ = h.service.LogActivity(user.ID, "saved_search_deleted", ip, ua, fiber.Map{"search_id": searchID})
	}(c.IP(), c.Get("User-Agent"))

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Saved search deleted successfully",
	})
}

// GetActivities - Get user activity log
func (h *UserHandler) GetActivities(c *fiber.Ctx) error {
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	result, err := h.service.GetUserActivities(user.ID, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get activities",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}

// GetStatistics - Get user statistics (admin only in production)
func (h *UserHandler) GetStatistics(c *fiber.Ctx) error {
	stats, err := h.service.GetStatistics()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get statistics",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}

// HealthCheck - Health check endpoint
func (h *UserHandler) HealthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "ok",
		"service": "user-service",
		"version": "1.0.0",
	})
}

// Validate - Print and return request body and headers, and ensure user exists in DB
func (h *UserHandler) Validate(c *fiber.Ctx) error {
	body := c.Body()
	headers := c.GetReqHeaders()

	// Log to console
	c.Context().Logger().Printf("Request Body: %s", string(body))
	c.Context().Logger().Printf("Request Headers: %+v", headers)

	// Get user claims and ensure user exists in DB
	claims, err := middleware.GetUserClaims(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Unauthorized",
			"body":    string(body),
			"headers": headers,
		})
	}

	// This will create the user if they don't exist
	user, err := h.service.GetOrCreateUser(claims)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to get or create user",
			"body":    string(body),
			"headers": headers,
		})
	}

	return c.JSON(fiber.Map{
		"body":    string(body),
		"headers": headers,
		"user": fiber.Map{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
	})
}
