package main

import (
	"fmt"
	"time"
)

// Course representa un curso completo
type Course struct {
	Name        string
	Level       string
	Topics      []string
	StartDate   time.Time
	Duration    time.Duration
	Instructor  string
	Students    []Student
	IsActive    bool
}

// Student representa un estudiante del curso
type Student struct {
	ID       int
	Name     string
	Email    string
	Progress float64 // Progreso del 0 al 100
	JoinedAt time.Time
}

// NewCourse crea una nueva instancia del curso
func NewCourse(name, level, instructor string) *Course {
	return &Course{
		Name:       name,
		Level:      level,
		Instructor: instructor,
		Topics:     []string{},
		Students:   []Student{},
		StartDate:  time.Now(),
		IsActive:   true,
	}
}

// AddTopic agrega un nuevo tema al curso
func (c *Course) AddTopic(topic string) {
	c.Topics = append(c.Topics, topic)
}

// RemoveTopic elimina un tema del curso
func (c *Course) RemoveTopic(topic string) bool {
	for i, t := range c.Topics {
		if t == topic {
			// Eliminar el tema usando slice
			c.Topics = append(c.Topics[:i], c.Topics[i+1:]...)
			return true
		}
	}
	return false
}

// AddStudent agrega un estudiante al curso
func (c *Course) AddStudent(student Student) {
	c.Students = append(c.Students, student)
}

// GetStudentByID busca un estudiante por su ID
func (c *Course) GetStudentByID(id int) *Student {
	for i := range c.Students {
		if c.Students[i].ID == id {
			return &c.Students[i]
		}
	}
	return nil
}

// UpdateStudentProgress actualiza el progreso de un estudiante
func (c *Course) UpdateStudentProgress(studentID int, progress float64) bool {
	student := c.GetStudentByID(studentID)
	if student != nil {
		// Validar que el progreso esté entre 0 y 100
		if progress >= 0 && progress <= 100 {
			student.Progress = progress
			return true
		}
	}
	return false
}

// GetAverageProgress calcula el progreso promedio de todos los estudiantes
func (c *Course) GetAverageProgress() float64 {
	if len(c.Students) == 0 {
		return 0
	}
	
	total := 0.0
	for _, student := range c.Students {
		total += student.Progress
	}
	
	return total / float64(len(c.Students))
}

// GetCourseInfo devuelve información resumida del curso
func (c *Course) GetCourseInfo() string {
	return fmt.Sprintf(`
Curso: %s
Nivel: %s
Instructor: %s
Temas: %d
Estudiantes: %d
Progreso Promedio: %.1f%%
Estado: %s
	`, 
		c.Name, 
		c.Level, 
		c.Instructor, 
		len(c.Topics), 
		len(c.Students), 
		c.GetAverageProgress(),
		c.getStatusString(),
	)
}

// getStatusString devuelve el estado del curso como string
func (c *Course) getStatusString() string {
	if c.IsActive {
		return "Activo"
	}
	return "Inactivo"
}

// GetTopicsAsString devuelve todos los temas como una cadena
func (c *Course) GetTopicsAsString() string {
	if len(c.Topics) == 0 {
		return "No hay temas registrados"
	}
	
	result := ""
	for i, topic := range c.Topics {
		if i > 0 {
			result += ", "
		}
		result += topic
	}
	return result
}
