# 🧪 LAB 3: Refactor REST API to Layered Architecture with Gin Framework

⏱️ **Time:** 90–120 minutes  

---

## 🎯 Objective
After completing this lab, students will be able to:
- Understand Layered Architecture in backend development
- Refactor existing code into layers
- Use Gin framework to build REST APIs
- Implement REST endpoints with cleaner and structured code

---

## Prerequisite
- Completed Lab 2: Basic REST API with Go + SQLite
- Understanding of:
  - struct
  - slice
  - database/sql
  - REST API concepts

---

## 🔹 Part A: Introduction to Layered Architecture

### Why Layered Architecture?
Problems in previous lab:
- All logic in `main.go`
- Hard to maintain
- Hard to extend

### Solution: Separate Responsibilities

| Layer | Responsibility |
|----|----|
| Handler | Handle HTTP request / response |
| Service | Business logic |
| Repository | Database access |
| Model | Data structure |

---

## 🔹 Part B: Create Repository and Initialize Project (GitHub First)

This section explains the **recommended workflow** for starting Lab 3 by creating
a GitHub repository first, then working locally.

---

### Step B1: Create Repository on GitHub

1. Go to **GitHub**
2. Click **New Repository**
3. Repository name: `go-api-gin-lab`
4. Choose **Public** or **Private**
5. (Optional) Skip adding README
6. Click **Create repository**

---

### Step B2: Clone Repository to Local Machine

Run the following commands:

```bash
git clone https://github.com/<your-username>/go-api-gin-lab.git
cd go-api-gin-lab
```

✅ This step already:
- Creates the project folder
- Initializes Git automatically

---

### Step B3: Initialize Go Module
Initialize the Go module (replace module name if needed):

```bash
go mod init example.com/student-api
go mod tidy
```
> 💡 **Note:**  
> `go mod init {module-name}`  
> - Initializes a new Go project  
> - Creates the `go.mod` file  
>
> `go mod tidy`  
> - Downloads required libraries  
> - Removes unused libraries  
> - Creates or updates the `go.sum` file

---

## 🔹 Part C: Install Gin Framework

```bash
go get -u github.com/gin-gonic/gin
```
> 💡 **Note:**  
> `go get` installs a dependency and updates `go.mod` and `go.sum`.

---

## 🔹 Part D: Project Structure
Refactor project structure as follows:
```bash
go-api-gin/
├─ go.mod
├─ main.go
├─ config/
│   └─ database.go
├─ models/
│   └─ student.go
├─ repositories/
│   └─ student_repository.go
├─ services/
│   └─ student_service.go
├─ handlers/
│   └─ student_handler.go
└─ students.db
```

---

## 🔹 Part E: Model Layer
**`models/student.go`**

```go
package models

type Student struct {
	Id    string  `json:"id"`
	Name  string  `json:"name"`
	Major string  `json:"major"`
	GPA   float64 `json:"gpa"`
}
```

---

## 🔹 Part F: Database Configuration Layer
**`config/database.go`**

```go
package config

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB() *sql.DB {
	db, err := sql.Open("sqlite3", "students.db")
	if err != nil {
		log.Fatal(err)
	}

	db.Exec(`
	CREATE TABLE IF NOT EXISTS students (
		id TEXT PRIMARY KEY,
		name TEXT,
		major TEXT,
		gpa REAL
	)
	`)

	return db
}
```

---

## 🔹 Part G: Repository Layer (Database Access)
**`repositories/student_repository.go`**

```go
package repositories

import (
	"database/sql"

	"example.com/student-api/models"
)

type StudentRepository struct {
	DB *sql.DB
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
		return nil, err
	}
	return &s, nil
}

func (r *StudentRepository) Create(s models.Student) error {
	_, err := r.DB.Exec(
		"INSERT INTO students (id, name, major, gpa) VALUES (?, ?, ?, ?)",
		s.Id, s.Name, s.Major, s.GPA,
	)
	return err
}
```

---

## 🔹 Part H: Service Layer (Business Logic)
**`services/student_service.go`**

```go
package services

import (
	"example.com/student-api/models"
	"example.com/student-api/repositories"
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
	return s.Repo.Create(student)
}
```

---

## 🔹 Part I: Handler Layer (Gin Controller)
**`handlers/student_handler.go`**

```go
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"example.com/student-api/services"
)

type StudentHandler struct {
	Service *services.StudentService
}

func (h *StudentHandler) GetStudents(c *gin.Context) {
	students, err := h.Service.GetStudents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, students)
}

func (h *StudentHandler) GetStudentByID(c *gin.Context) {
	id := c.Param("id")
	student, err := h.Service.GetStudentByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}
	c.JSON(http.StatusOK, student)
}

func (h *StudentHandler) CreateStudent(c *gin.Context) {
	var student models.Student
	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.CreateStudent(student); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, student)
}
```

---

## 🔹 Part J: Main Application Setup
**`main.go`**

```go
package main

import (
	"github.com/gin-gonic/gin"

	"example.com/student-api/config"
	"example.com/student-api/handlers"
	"example.com/student-api/repositories"
	"example.com/student-api/services"
)

func main() {
	db := config.InitDB()

	repo := &repositories.StudentRepository{DB: db}
	service := &services.StudentService{Repo: repo}
	handler := &handlers.StudentHandler{Service: service}

	r := gin.Default()

	r.GET("/students", handler.GetStudents)
	r.GET("/students/:id", handler.GetStudentByID)
	r.POST("/students", handler.CreateStudent)

	r.Run(":8080")
}
```

---

## 🔹 Part K: Test API
### POST Student

```json
POST /students
{
  "id": "66090001",
  "name": "John Doe",
  "major": "Computer Science",
  "gpa": 3.8
}
```

### GET All Students
```bash
GET /students
```

### GET Student by ID
```bash
GET /students/66090001
```

---

✅ Lab Checkpoint
- [ ] Project refactored into layers
- [ ] Gin framework working
- [ ] GET ALL works
- [ ] GET by ID works
- [ ] POST works
