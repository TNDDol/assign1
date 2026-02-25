package errors

import "errors"

var (
	ErrStudentNotFound = errors.New("student not found")
	ErrStudentExists   = errors.New("student already exists")
	ErrInvalidID       = errors.New("invalid student ID")
	ErrInvalidName     = errors.New("invalid student name")
	ErrInvalidGPA      = errors.New("invalid student GPA")
)
