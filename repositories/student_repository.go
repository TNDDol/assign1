package repositories

import (
	"database/sql"
	"strings"
	"student/errors"
	"student/models"
)

type StudentRepository struct {
	DB *sql.DB
}

func NewStudentRepository(db *sql.DB) *StudentRepository {
	return &StudentRepository{DB: db}
}

func (r *StudentRepository) GetAll() ([]models.Student, error) {
	rows, err := r.DB.Query("SELECT id, name, major, gpa FROM students")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.Student
	for rows.Next() {
		var s models.Student
		rows.Scan(&s.Id, &s.Name, &s.Major, &s.GPA)
		students = append(students, s)
	}
	return students, nil
}

func (r *StudentRepository) GetByID(id string) (*models.Student, error) {
	row := r.DB.QueryRow(
		"SELECT id, name, major, gpa FROM students WHERE id = ?",
		id,
	)

	var s models.Student
	err := row.Scan(&s.Id, &s.Name, &s.Major, &s.GPA)
	if err != nil {
		return nil, errors.ErrStudentNotFound
	}
	return &s, nil
}

func (r *StudentRepository) Create(s models.Student) error {
	_, err := r.DB.Exec(
		"INSERT INTO students (id, name, major, gpa) VALUES (?, ?, ?, ?)",
		s.Id, s.Name, s.Major, s.GPA,
	)

	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			return errors.ErrStudentExists
		}
		return err
	}

	return nil
}

func (r *StudentRepository) Update(s models.Student) error {
	res, err := r.DB.Exec(
		"UPDATE students SET name=?, major=?, gpa=? WHERE id=?",
		s.Name, s.Major, s.GPA, s.Id,
	)

	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.ErrStudentNotFound
	}
	return nil
}

func (r *StudentRepository) Delete(id string) error {
	res, err := r.DB.Exec("DELETE FROM students WHERE id=?", id)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.ErrStudentNotFound
	}
	return nil
}
