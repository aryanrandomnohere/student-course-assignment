package handlers

import (
	"student-course-assignment/config"
	"student-course-assignment/models"

	"github.com/gofiber/fiber/v3"
)

func CreateStudent(c fiber.Ctx) error {
	student := new(models.Student)

	if err := c.Bind().Body(student); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Check if student already exists
	if err := config.DB.
		Where("email = ?", student.Email).
		First(&models.Student{}).Error; err == nil {

		return c.Status(fiber.StatusConflict).
			JSON(fiber.Map{"error": "Student already exists"})
	}

	// Create student
	if err := config.DB.Create(student).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": "Failed to create student"})
	}

	return c.Status(fiber.StatusCreated).JSON(student)
}


func GetAllStudents(c fiber.Ctx) error {
	var students []models.Student
	if err := config.DB.Find(&students).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch students"})
	}
	return c.JSON(students)
}

func GetStudent(c fiber.Ctx) error {
	id := c.Params("id")
	var student models.Student

	if err := config.DB.
		Preload("Enrollments.Course").
		Preload("Submissions.Assignment").
		First(&student, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Student not found"})
	}

	return c.JSON(student)
}

//Get student by email
func GetStudentByEmail(c fiber.Ctx) error {
	email := c.Params("email")
	var student models.Student
	if err := config.DB.Preload("Enrollments.Course").Preload("Submissions.Assignment").Where("email = ?", email).First(&student).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Student not found"})
	}
	return c.JSON(student)
}

func UpdateStudent(c fiber.Ctx) error {
	id := c.Params("id")
	var student models.Student

	if err := config.DB.First(&student, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Student not found"})
	}

	patch := new(models.Student)
	if err := c.Bind().Body(patch); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	student.FirstName = patch.FirstName
	student.LastName = patch.LastName
	student.Email = patch.Email

	if err := config.DB.Save(&student).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update student"})
	}

	return c.JSON(student)
}

func DeleteStudent(c fiber.Ctx) error {
	id := c.Params("id")
	var student models.Student

	if err := config.DB.First(&student, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Student not found"})
	}

	if err := config.DB.Delete(&student).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete student"})
	}

	return c.JSON(fiber.Map{"message": "Student deleted successfully"})
}
 













































































