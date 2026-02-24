package handlers

import (
	"laundry-backend/database"
	"laundry-backend/models"
	"laundry-backend/utils"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GetUsers returns a paginated, filtered, and sorted list of users.
// Supports: search, role, status (active/archived/all), page, limit, sort_by, order.
func GetUsers(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	search := c.Query("search", "")
	role := c.Query("role", "")
	status := c.Query("status", "active")
	sortBy := c.Query("sort_by", "created_at")
	order := c.Query("order", "desc")

	offset := (page - 1) * limit

	var db *gorm.DB
	if status == "archived" {
		db = database.DB.Unscoped().Where("deleted_at IS NOT NULL")
	} else if status == "all" {
		db = database.DB.Unscoped()
	} else {
		db = database.DB.Where("deleted_at IS NULL")
	}

	if search != "" {
		db = db.Where("name ILIKE ? OR email ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	if role != "" {
		db = db.Where("role = ?", role)
	}

	// Validate sort column to prevent SQL injection
	allowedSort := map[string]bool{"name": true, "email": true, "role": true, "created_at": true}
	if !allowedSort[sortBy] {
		sortBy = "created_at"
	}
	if strings.ToLower(order) != "asc" {
		order = "desc"
	}

	var total int64
	db.Model(&models.User{}).Count(&total)

	var users []models.User
	if err := db.Order(sortBy + " " + order).Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data": fiber.Map{
			"users": users,
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

// CreateUser creates a new user account with hashed password.
func CreateUser(c *fiber.Ctx) error {
	type Input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	var input Input
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "error", "message": "Invalid input"})
	}

	hash, err := utils.HashPassword(input.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Failed to hash password"})
	}

	user := models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: hash,
		Role:     input.Role,
	}

	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"status": "error", "message": "Email already exists"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"status": "success", "message": "User created", "data": user})
}

// GetUser returns a single user by ID.
func GetUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User
	if err := database.DB.Unscoped().First(&user, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "message": "User not found"})
	}
	return c.JSON(fiber.Map{"status": "success", "data": user})
}

// UpdateUser updates user name, email, and role.
func UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "message": "User not found"})
	}

	type Input struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	var input Input
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "error", "message": "Invalid input"})
	}

	database.DB.Model(&user).Updates(map[string]interface{}{
		"name":  input.Name,
		"email": input.Email,
		"role":  input.Role,
	})

	return c.JSON(fiber.Map{"status": "success", "message": "User updated", "data": user})
}

// ArchiveUser soft-deletes a user (sets deleted_at).
func ArchiveUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "message": "User not found"})
	}
	database.DB.Delete(&user)
	return c.JSON(fiber.Map{"status": "success", "message": "User archived"})
}

// RestoreUser restores a soft-deleted user.
func RestoreUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User
	if err := database.DB.Unscoped().First(&user, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "message": "User not found"})
	}
	database.DB.Unscoped().Model(&user).Update("deleted_at", nil)
	return c.JSON(fiber.Map{"status": "success", "message": "User restored"})
}

// PermanentDeleteUser hard-deletes a user from the database.
func PermanentDeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User
	if err := database.DB.Unscoped().First(&user, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "message": "User not found"})
	}
	database.DB.Unscoped().Delete(&user)
	return c.JSON(fiber.Map{"status": "success", "message": "User permanently deleted"})
}
