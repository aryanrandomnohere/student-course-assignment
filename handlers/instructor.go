package handlers

import (
	"student-course-assignment/config"
	"student-course-assignment/models"

	"github.com/gofiber/fiber/v3"
)

// CreateInstructor creates a new instructor
func CreateInstructor(c fiber.Ctx) error {
	instructor := new(models.Instructor)

	if err := c.Bind().Body(instructor); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := config.DB.Create(&instructor).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create instructor",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(instructor)
}

// GetAllInstructors retrieves all instructors
func GetAllInstructors(c fiber.Ctx) error {
	var instructors []models.Instructor

	if err := config.DB.Find(&instructors).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch instructors",
		})
	}

	return c.JSON(instructors)
}

// GetInstructor retrieves a specific instructor by ID
func GetInstructor(c fiber.Ctx) error {
	id := c.Params("id")
	var instructor models.Instructor

	if err := config.DB.Preload("Courses").First(&instructor, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Instructor not found",
		})
	}

	return c.JSON(instructor)
}

// UpdateInstructor updates an instructor's information
func UpdateInstructor(c fiber.Ctx) error {
	id := c.Params("id")
	var instructor models.Instructor

	if err := config.DB.First(&instructor, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Instructor not found",
		})
	}

	if err := c.Bind().Body(&instructor); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := config.DB.Save(&instructor).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update instructor",
		})
	}

	return c.JSON(instructor)
}

// DeleteInstructor deletes an instructor (soft delete)
func DeleteInstructor(c fiber.Ctx) error {
	id := c.Params("id")
	var instructor models.Instructor

	if err := config.DB.First(&instructor, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Instructor not found",
		})
	}

	if err := config.DB.Delete(&instructor).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete instructor",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Instructor deleted successfully",
	})
}
