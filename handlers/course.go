package handlers

import (
	"student-course-assignment/config"
	"student-course-assignment/models"

	"github.com/gofiber/fiber/v3"
)

// CreateCourse creates a new course
func CreateCourse(c fiber.Ctx) error {
	course := new(models.Course)

	if err := c.Bind().Body(course); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	// Verify instructor exists
	var instructor models.Instructor
	if err := config.DB.First(&instructor, course.InstructorID).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Instructor not found",
		})
	}

	if err := config.DB.Create(&course).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create course",
		})
	}

	// Load instructor data
	config.DB.Preload("Instructor").First(&course, course.ID)

	return c.Status(fiber.StatusCreated).JSON(course)
}

// GetAllCourses retrieves all courses
func GetAllCourses(c fiber.Ctx) error {
	var courses []models.Course

	if err := config.DB.Preload("Instructor").Find(&courses).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch courses",
		})
	}

	return c.JSON(courses)
}

// GetCourse retrieves a specific course by ID
func GetCourse(c fiber.Ctx) error {
	id := c.Params("id")
	var course models.Course

	if err := config.DB.Preload("Instructor").Preload("Enrollments.Student").
		Preload("Assignments").First(&course, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Course not found",
		})
	}

	return c.JSON(course)
}

//Get Course by code
func GetCourseByCode(c fiber.Ctx) error {
	code := c.Params("code")
	var course models.Course
	if err := config.DB.Preload("Instructor").Preload("Enrollments.Student").
		Preload("Assignments").Where("code = ?", code).First(&course).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Course not found",
		})
	}
	return c.JSON(course)
}

// UpdateCourse updates a course's information
func UpdateCourse(c fiber.Ctx) error {
	id := c.Params("id")
	var course models.Course

	if err := config.DB.First(&course, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Course not found",
		})
	}

	if err := c.Bind().Body(&course); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := config.DB.Save(&course).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update course",
		})
	}

	// Load instructor data
	config.DB.Preload("Instructor").First(&course, course.ID)

	return c.JSON(course)
}

// DeleteCourse deletes a course (soft delete)
func DeleteCourse(c fiber.Ctx) error {
	id := c.Params("id")
	var course models.Course

	if err := config.DB.First(&course, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Course not found",
		})
	}

	if err := config.DB.Delete(&course).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete course",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Course deleted successfully",
	})
}
