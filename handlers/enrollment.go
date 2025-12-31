package handlers

import (
	"student-course-assignment/config"
	"student-course-assignment/models"

	"github.com/gofiber/fiber/v3"
)

// EnrollStudent enrolls a student in a course
func EnrollStudent(c fiber.Ctx) error {
	enrollment := new(models.Enrollment)

	if err := c.Bind().Body(enrollment); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Verify student exists
	var student models.Student
	if err := config.DB.First(&student, enrollment.StudentID).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Student not found",
		})
	}

	// Verify course exists
	var course models.Course
	if err := config.DB.First(&course, enrollment.CourseID).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Course not found",
		})
	}

	// Check if already enrolled
	var existingEnrollment models.Enrollment
	if err := config.DB.Where("student_id = ? AND course_id = ?", enrollment.StudentID, enrollment.CourseID).
		First(&existingEnrollment).Error; err == nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "Student already enrolled in this course",
		})
	}

	// Set default status
	if enrollment.Status == "" {
		enrollment.Status = "active"
	}

	if err := config.DB.Create(&enrollment).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to enroll student",
		})
	}

	// Load relationships
	config.DB.Preload("Student").Preload("Course").First(&enrollment, enrollment.ID)

	return c.Status(fiber.StatusCreated).JSON(enrollment)
}

// GetEnrollments retrieves all enrollments
func GetEnrollments(c fiber.Ctx) error {
	var enrollments []models.Enrollment

	if err := config.DB.Preload("Student").Preload("Course").Find(&enrollments).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch enrollments",
		})
	}

	return c.JSON(enrollments)
}

// GetEnrollment retrieves a specific enrollment by ID
func GetEnrollment(c fiber.Ctx) error {
	id := c.Params("id")
	var enrollment models.Enrollment

	if err := config.DB.Preload("Student").Preload("Course.Instructor").
		First(&enrollment, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Enrollment not found",
		})
	}

	return c.JSON(enrollment)
}

// UpdateEnrollment updates an enrollment's information (e.g., grade, status)
func UpdateEnrollment(c fiber.Ctx) error {
	id := c.Params("id")
	var enrollment models.Enrollment

	if err := config.DB.First(&enrollment, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Enrollment not found",
		})
	}

	if err := c.Bind().Body(&enrollment); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := config.DB.Save(&enrollment).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update enrollment",
		})
	}

	// Load relationships
	config.DB.Preload("Student").Preload("Course").First(&enrollment, enrollment.ID)

	return c.JSON(enrollment)
}

// DeleteEnrollment deletes an enrollment (soft delete)
func DeleteEnrollment(c fiber.Ctx) error {
	id := c.Params("id")
	var enrollment models.Enrollment

	if err := config.DB.First(&enrollment, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Enrollment not found",
		})
	}

	if err := config.DB.Delete(&enrollment).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete enrollment",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Enrollment deleted successfully",
	})
}
