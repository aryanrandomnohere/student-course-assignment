package main

import (
	"log"
	"os"

	"student-course-assignment/config"
	"student-course-assignment/handlers"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

func main() {
	app := fiber.New(fiber.Config{
		AppName: "Student-Course-Assignment Management System",
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},
	}))

	config.ConnectDatabase()

	api := app.Group("/api/v1")

	api.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "OK",
			"message": "Backend is Running",
		})
	})

	students := api.Group("/students")
	students.Post("/", handlers.CreateStudent)
	students.Get("/", handlers.GetAllStudents)
	students.Get("/email/:email", handlers.GetStudentByEmail)
	students.Get("/:id", handlers.GetStudent)
	students.Put("/:id", handlers.UpdateStudent)
	students.Delete("/:id", handlers.DeleteStudent)

	instructors := api.Group("/instructors")
	instructors.Post("/", handlers.CreateInstructor)
	instructors.Get("/", handlers.GetAllInstructors)
	instructors.Get("/:id", handlers.GetInstructor)
	instructors.Put("/:id", handlers.UpdateInstructor)
	instructors.Delete("/:id", handlers.DeleteInstructor)

	courses := api.Group("/courses")
	courses.Post("/", handlers.CreateCourse)
	courses.Get("/", handlers.GetAllCourses)
	courses.Get("/code/:code", handlers.GetCourseByCode)
	courses.Get("/:id", handlers.GetCourse)
	courses.Put("/:id", handlers.UpdateCourse)
	courses.Delete("/:id", handlers.DeleteCourse)

	enrollments := api.Group("/enrollments")
	enrollments.Post("/", handlers.EnrollStudent)
	enrollments.Get("/", handlers.GetEnrollments)
	enrollments.Get("/:id", handlers.GetEnrollment)
	enrollments.Put("/:id", handlers.UpdateEnrollment)
	enrollments.Delete("/:id", handlers.DeleteEnrollment)

	assignments := api.Group("/assignments")
	assignments.Post("/", handlers.CreateAssignment)
	assignments.Get("/", handlers.GetAllAssignments)
	assignments.Get("/:id", handlers.GetAssignment)
	assignments.Put("/:id", handlers.UpdateAssignment)
	assignments.Delete("/:id", handlers.DeleteAssignment)

	submissions := api.Group("/submissions")
	submissions.Post("/", handlers.SubmitAssignment)
	submissions.Get("/", handlers.GetAllSubmissions)
	submissions.Get("/:id", handlers.GetSubmission)
	submissions.Put("/:id/grade", handlers.GradeSubmission)
	submissions.Delete("/:id", handlers.DeleteSubmission)

	reports := api.Group("/reports")
	reports.Get("/students", handlers.GetStudentReport)
	reports.Get("/courses", handlers.GetCourseReport)
	reports.Get("/instructors", handlers.GetInstructorReport)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Fatal(app.Listen(":" + port))
}
 













































































