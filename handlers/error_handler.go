package handlers

import (
	"net/http"
	appErr "student/errors"

	"github.com/gin-gonic/gin"
)

func handleError(c *gin.Context, err error) {

	switch err {

	case appErr.ErrStudentNotFound:
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Student not found",
		})

	case appErr.ErrStudentExists:
		c.JSON(http.StatusConflict, gin.H{
			"error": "Student already exists",
		})

	case appErr.ErrInvalidID:
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid student ID",
		})

	case appErr.ErrInvalidName:
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid student name",
		})

	case appErr.ErrInvalidGPA:
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid student GPA",
		})

	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
	}
}
