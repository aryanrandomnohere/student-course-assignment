package handlers

import (
	"student-course-assignment/config"

	"github.com/gofiber/fiber/v3"
)

// StudentReport represents a student with their enrollment and submission details
type StudentReport struct {
	StudentID        uint    `json:"student_id"`
	StudentName      string  `json:"student_name"`
	Email            string  `json:"email"`
	TotalEnrollments int64   `json:"total_enrollments"`
	TotalSubmissions int64   `json:"total_submissions"`
	AverageGrade     float64 `json:"average_grade"`
}

// CourseReport represents course statistics
type CourseReport struct {
	CourseID           uint    `json:"course_id"`
	CourseName         string  `json:"course_name"`
	CourseCode         string  `json:"course_code"`
	InstructorName     string  `json:"instructor_name"`
	TotalEnrollments   int64   `json:"total_enrollments"`
	TotalAssignments   int64   `json:"total_assignments"`
	TotalSubmissions   int64   `json:"total_submissions"`
	AverageSubmissions float64 `json:"average_submissions_per_assignment"`
}

// InstructorReport represents instructor statistics
type InstructorReport struct {
	InstructorID     uint   `json:"instructor_id"`
	InstructorName   string `json:"instructor_name"`
	Department       string `json:"department"`
	TotalCourses     int64  `json:"total_courses"`
	TotalStudents    int64  `json:"total_students"`
	TotalAssignments int64  `json:"total_assignments"`
}

// GetStudentReport - Complex query to get student statistics
func GetStudentReport(c fiber.Ctx) error {
	var reports []StudentReport

	query := `
		SELECT
			s.id AS student_id,
			CONCAT(s.first_name, ' ', s.last_name) AS student_name,
			s.email,
			COUNT(DISTINCT e.id) AS total_enrollments,
			COUNT(DISTINCT sub.id) AS total_submissions,
			COALESCE(AVG(sub.grade), 0) AS average_grade
		FROM students s
		LEFT JOIN enrollments e
			ON e.student_id = s.id AND e.deleted_at IS NULL
		LEFT JOIN submissions sub
			ON sub.student_id = s.id AND sub.deleted_at IS NULL
		WHERE s.deleted_at IS NULL
		GROUP BY s.id, s.first_name, s.last_name, s.email
		ORDER BY total_enrollments DESC, student_name
	`

	if err := config.DB.Raw(query).Scan(&reports).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch student report",
		})
	}

	return c.JSON(reports)
}

// GetCourseReport - Complex query to get course statistics
func GetCourseReport(c fiber.Ctx) error {
	var reports []CourseReport

	query := `
		SELECT
			c.id AS course_id,
			c.name AS course_name,
			c.code AS course_code,
			COALESCE(CONCAT(i.first_name, ' ', i.last_name), '') AS instructor_name,
			COUNT(DISTINCT e.id) AS total_enrollments,
			COUNT(DISTINCT a.id) AS total_assignments,
			COUNT(DISTINCT sub.id) AS total_submissions,
			CASE
				WHEN COUNT(DISTINCT a.id) > 0
				THEN (COUNT(DISTINCT sub.id) * 1.0) / COUNT(DISTINCT a.id)
				ELSE 0
			END AS average_submissions_per_assignment
		FROM courses c
		LEFT JOIN instructors i
			ON i.id = c.instructor_id AND i.deleted_at IS NULL
		LEFT JOIN enrollments e
			ON e.course_id = c.id AND e.deleted_at IS NULL
		LEFT JOIN assignments a
			ON a.course_id = c.id AND a.deleted_at IS NULL
		LEFT JOIN submissions sub
			ON sub.assignment_id = a.id AND sub.deleted_at IS NULL
		WHERE c.deleted_at IS NULL
		GROUP BY c.id, c.name, c.code, i.first_name, i.last_name
		ORDER BY total_enrollments DESC, course_name
	`

	if err := config.DB.Raw(query).Scan(&reports).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch course report",
		})
	}

	return c.JSON(reports)
}

// GetInstructorReport - Complex query to get instructor statistics
func GetInstructorReport(c fiber.Ctx) error {
	var reports []InstructorReport

	query := `
		SELECT
			i.id AS instructor_id,
			CONCAT(i.first_name, ' ', i.last_name) AS instructor_name,
			i.department,
			COUNT(DISTINCT c.id) AS total_courses,
			COUNT(DISTINCT e.student_id) AS total_students,
			COUNT(DISTINCT a.id) AS total_assignments
		FROM instructors i
		LEFT JOIN courses c
			ON c.instructor_id = i.id AND c.deleted_at IS NULL
		LEFT JOIN enrollments e
			ON e.course_id = c.id AND e.deleted_at IS NULL
		LEFT JOIN assignments a
			ON a.course_id = c.id AND a.deleted_at IS NULL
		WHERE i.deleted_at IS NULL
		GROUP BY i.id, i.first_name, i.last_name, i.department
		ORDER BY total_courses DESC, instructor_name
	`

	if err := config.DB.Raw(query).Scan(&reports).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch instructor report",
		})
	}

	return c.JSON(reports)
}
