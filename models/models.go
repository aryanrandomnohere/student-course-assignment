package models

import (
	"time"

	"gorm.io/gorm"
)

type Student struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	FirstName string         `gorm:"size:100;not null" json:"first_name"`
	LastName  string         `gorm:"size:100;not null" json:"last_name"`
	Email     string         `gorm:"size:255;unique;not null" json:"email"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Enrollments []Enrollment `gorm:"foreignKey:StudentID" json:"enrollments,omitempty"`
	Submissions []Submission `gorm:"foreignKey:StudentID" json:"submissions,omitempty"`
}

type Instructor struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	FirstName  string         `gorm:"size:100;not null" json:"first_name"`
	LastName   string         `gorm:"size:100;not null" json:"last_name"`
	Email      string         `gorm:"size:255;unique;not null" json:"email"`
	Department string         `gorm:"size:100" json:"department"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`

	Courses []Course `gorm:"foreignKey:InstructorID" json:"courses,omitempty"`
}

type Course struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"size:200;not null" json:"name"`
	Code         string         `gorm:"size:50;unique;not null" json:"code"`
	Description  string         `gorm:"type:text" json:"description"`
	Credits      int            `gorm:"not null" json:"credits"`
	InstructorID uint           `gorm:"not null" json:"instructor_id"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	Instructor  Instructor   `gorm:"foreignKey:InstructorID" json:"instructor,omitempty"`
	Enrollments []Enrollment `gorm:"foreignKey:CourseID" json:"enrollments,omitempty"`
	Assignments []Assignment `gorm:"foreignKey:CourseID" json:"assignments,omitempty"`
}

type Enrollment struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	StudentID  uint           `gorm:"not null" json:"student_id"`
	CourseID   uint           `gorm:"not null" json:"course_id"`
	EnrolledAt time.Time      `gorm:"autoCreateTime" json:"enrolled_at"`
	Status     string         `gorm:"size:50;default:'active'" json:"status"`
	Grade      *string        `gorm:"size:5" json:"grade,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`

	Student Student `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Course  Course  `gorm:"foreignKey:CourseID" json:"course,omitempty"`
}

type Assignment struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	CourseID    uint           `gorm:"not null" json:"course_id"`
	Title       string         `gorm:"size:200;not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	DueDate     time.Time      `gorm:"not null" json:"due_date"`
	MaxPoints   int            `gorm:"not null" json:"max_points"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Course      Course       `gorm:"foreignKey:CourseID" json:"course,omitempty"`
	Submissions []Submission `gorm:"foreignKey:AssignmentID" json:"submissions,omitempty"`
}

type Submission struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	AssignmentID uint           `gorm:"not null" json:"assignment_id"`
	StudentID    uint           `gorm:"not null" json:"student_id"`
	Content      string         `gorm:"type:text" json:"content"`
	FilePath     string         `gorm:"size:500" json:"file_path,omitempty"`
	SubmittedAt  time.Time      `gorm:"autoCreateTime" json:"submitted_at"`
	Grade        *int           `json:"grade,omitempty"`
	Feedback     string         `gorm:"type:text" json:"feedback,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	Assignment Assignment `gorm:"foreignKey:AssignmentID" json:"assignment,omitempty"`
	Student    Student    `gorm:"foreignKey:StudentID" json:"student,omitempty"`
}
 






























































































