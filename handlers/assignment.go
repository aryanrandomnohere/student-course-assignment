package handlers

import (
	"student-course-assignment/config"
	"student-course-assignment/models"

	"github.com/gofiber/fiber/v3"
)

// CreateAssignment creates a new assignment for a course
func CreateAssignment(c fiber.Ctx) error {
	assignment := new(models.Assignment)

	if err := c.Bind().Body(assignment); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Verify course exists
	var course models.Course
	if err := config.DB.First(&course, assignment.CourseID).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Course not found",
		})
	}

	if err := config.DB.Create(&assignment).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create assignment",
		})
	}

	// Load course data
	config.DB.Preload("Course").First(&assignment, assignment.ID)

	return c.Status(fiber.StatusCreated).JSON(assignment)
}

// GetAllAssignments retrieves all assignments
func GetAllAssignments(c fiber.Ctx) error {
	var assignments []models.Assignment

	if err := config.DB.Preload("Course").Find(&assignments).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch assignments",
		})
	}

	return c.JSON(assignments)
}

// GetAssignment retrieves a specific assignment by ID
func GetAssignment(c fiber.Ctx) error {
	id := c.Params("id")
	var assignment models.Assignment

	if err := config.DB.Preload("Course.Instructor").Preload("Submissions.Student").
		First(&assignment, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Assignment not found",
		})
	}

	return c.JSON(assignment)
}

// UpdateAssignment updates an assignment's information
func UpdateAssignment(c fiber.Ctx) error {
	id := c.Params("id")
	var assignment models.Assignment

	if err := config.DB.First(&assignment, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Assignment not found",
		})
	}

	if err := c.Bind().Body(&assignment); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := config.DB.Save(&assignment).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update assignment",
		})
	}

	// Load course data
	config.DB.Preload("Course").First(&assignment, assignment.ID)

	return c.JSON(assignment)
}

// DeleteAssignment deletes an assignment (soft delete)
func DeleteAssignment(c fiber.Ctx) error {
	id := c.Params("id")
	var assignment models.Assignment

	if err := config.DB.First(&assignment, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Assignment not found",
		})
	}

	if err := config.DB.Delete(&assignment).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete assignment",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Assignment deleted successfully",
	})
}
