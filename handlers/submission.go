package handlers

import (
	"student-course-assignment/config"
	"student-course-assignment/models"

	"github.com/gofiber/fiber/v3"
)

// SubmitAssignment allows a student to submit an assignment
func SubmitAssignment(c fiber.Ctx) error {
	submission := new(models.Submission)

	if err := c.Bind().Body(submission); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Verify assignment exists
	var assignment models.Assignment
	if err := config.DB.First(&assignment, submission.AssignmentID).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Assignment not found",
		})
	}

	// Verify student exists 
	var student models.Student 
	if err := config.DB.First(&student, submission.StudentID).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{ 
			"error": "Student not found",
		})
	}

	// Check if student is enrolled in the course
	var enrollment models.Enrollment
	if err := config.DB.Where("student_id = ? AND course_id = ?", submission.StudentID, assignment.CourseID).
		First(&enrollment).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Student is not enrolled in this course",
		})
	}

	if err := config.DB.Create(&submission).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to submit assignment",
		})
	}

	// Load relationships
	config.DB.Preload("Assignment").Preload("Student").First(&submission, submission.ID)

	return c.Status(fiber.StatusCreated).JSON(submission)
}

// GetAllSubmissions retrieves all submissions
func GetAllSubmissions(c fiber.Ctx) error {
	var submissions []models.Submission

	if err := config.DB.Preload("Assignment").Preload("Student").Find(&submissions).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch submissions",
		})
	}

	return c.JSON(submissions)
}

// GetSubmission retrieves a specific submission by ID
func GetSubmission(c fiber.Ctx) error {
	id := c.Params("id")
	var submission models.Submission

	if err := config.DB.Preload("Assignment.Course").Preload("Student").
		First(&submission, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Submission not found",
		})
	}

	return c.JSON(submission)
}

// GradeSubmission allows grading a submission
func GradeSubmission(c fiber.Ctx) error {
	id := c.Params("id")
	var submission models.Submission

	if err := config.DB.First(&submission, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Submission not found",
		})
	}

	// Parse grade and feedback from request body
	type GradeRequest struct {
		Grade    int    `json:"grade"`
		Feedback string `json:"feedback"`
	}

	gradeReq := new(GradeRequest)
	if err := c.Bind().Body(gradeReq); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	submission.Grade = &gradeReq.Grade
	submission.Feedback = gradeReq.Feedback

	if err := config.DB.Save(&submission).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to grade submission",
		})
	}

	// Load relationships
	config.DB.Preload("Assignment").Preload("Student").First(&submission, submission.ID)

	return c.JSON(submission)
}

// DeleteSubmission deletes a submission (soft delete)
func DeleteSubmission(c fiber.Ctx) error {
	id := c.Params("id")
	var submission models.Submission

	if err := config.DB.First(&submission, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Submission not found",
		})
	}

	if err := config.DB.Delete(&submission).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete submission",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Submission deleted successfully",
	})
}
