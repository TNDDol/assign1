package services

import (
	"student/errors"
	"student/models"
	"student/repositories"
)

type StudentService struct {
	Repo *repositories.StudentRepository
}

func (s *StudentService) GetStudents() ([]models.Student, error) {

	return s.Repo.GetAll()
}

func (s *StudentService) GetStudentByID(id string) (*models.Student, error) {

	return s.Repo.GetByID(id)
}

func (s *StudentService) CreateStudent(student models.Student) error {

	if student.Id == "" {
		return errors.ErrInvalidID
	}

	if student.Name == "" {
		return errors.ErrInvalidName
	}

	return s.Repo.Create(student)
}

func (s *StudentService) UpdateStudent(student models.Student) (*models.Student, error) {

	if student.Id == "" {
		return nil, errors.ErrInvalidID
	}

	if student.Name == "" {
		return nil, errors.ErrInvalidName
	}

	if student.GPA < 0 || student.GPA > 4 {
		return nil, errors.ErrInvalidGPA
	}

	err := s.Repo.Update(student)
	if err != nil {
		return nil, err
	}

	return s.Repo.GetByID(student.Id)
}

func (s *StudentService) DeleteStudent(id string) error {

	if id == "" {
		return errors.ErrInvalidID
	}

	return s.Repo.Delete(id)
}
