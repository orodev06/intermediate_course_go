package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

// Variable global para el curso
var goCourse *Course

func main() {
	fmt.Println("🚀 Iniciando Curso de Go Intermedio...")
	
	// Inicializar el curso con datos de ejemplo
	initializeCourse()
	
	// Configurar rutas
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/course", courseInfoHandler)
	http.HandleFunc("/course/add-topic", addTopicHandler)
	http.HandleFunc("/course/add-student", addStudentHandler)
	http.HandleFunc("/course/students", studentsHandler)
	http.HandleFunc("/course/update-progress", updateProgressHandler)
	
	// Iniciar servidor
	port := ":8080"
	fmt.Printf("🌐 Servidor iniciado en http://localhost%s\n", port)
	fmt.Printf("📚 Curso: %s\n", goCourse.Name)
	fmt.Printf("👥 Estudiantes registrados: %d\n", len(goCourse.Students))
	log.Fatal(http.ListenAndServe(port, nil))
}

// initializeCourse crea y configura el curso con datos de ejemplo
func initializeCourse() {
	// Crear el curso
	goCourse = NewCourse("Go Intermedio", "Intermedio", "Prof. GoLang")
	
	// Agregar temas del curso
	topics := []string{
		"Structs y Métodos",
		"Interfaces",
		"Goroutines y Concurrencia",
		"Testing",
		"Manejo de Errores",
		"APIs y HTTP",
		"Bases de Datos",
	}
	
	for _, topic := range topics {
		goCourse.AddTopic(topic)
	}
	
	// Agregar estudiantes de ejemplo
	students := []Student{
		{ID: 1, Name: "Ana García", Email: "ana@email.com", Progress: 75.0, JoinedAt: time.Now().AddDate(0, -1, 0)},
		{ID: 2, Name: "Carlos López", Email: "carlos@email.com", Progress: 45.0, JoinedAt: time.Now().AddDate(0, -2, 0)},
		{ID: 3, Name: "María Rodríguez", Email: "maria@email.com", Progress: 90.0, JoinedAt: time.Now().AddDate(0, -1, -15)},
	}
	
	for _, student := range students {
		goCourse.AddStudent(student)
	}
	
	fmt.Println("✅ Curso inicializado con éxito")
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, `
		<!DOCTYPE html>
		<html>
		<head>
			<title>Curso de Go Intermedio</title>
			<style>
				body { font-family: Arial, sans-serif; margin: 40px; background-color: #f5f5f5; }
				h1 { color: #00ADD8; text-align: center; }
				.container { max-width: 800px; margin: 0 auto; background: white; padding: 30px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
				.nav { background: #00ADD8; padding: 15px; border-radius: 5px; margin-bottom: 20px; }
				.nav a { color: white; text-decoration: none; margin-right: 20px; padding: 8px 15px; border-radius: 3px; }
				.nav a:hover { background: rgba(255,255,255,0.2); }
				.info-box { background: #e8f4fd; padding: 15px; border-radius: 5px; margin: 10px 0; border-left: 4px solid #00ADD8; }
			</style>
		</head>
		<body>
			<div class="container">
				<h1>🐹 Bienvenido al Curso de Go Intermedio</h1>
				
				<div class="nav">
					<a href="/">🏠 Inicio</a>
					<a href="/course">📚 Información del Curso</a>
					<a href="/course/students">👥 Estudiantes</a>
					<a href="/health">💚 Estado del Servidor</a>
				</div>
				
				<div class="info-box">
					<h3>🚀 Lo que aprenderás:</h3>
					<p><strong>Structs y Métodos:</strong> Organizar datos y comportamiento</p>
					<p><strong>Interfaces:</strong> Contratos para tipos</p>
					<p><strong>Goroutines:</strong> Concurrencia en Go</p>
					<p><strong>Testing:</strong> Código robusto y confiable</p>
				</div>
				
				<div class="info-box">
					<h3>📊 Estadísticas del Curso:</h3>
					<p><strong>Temas:</strong> %d</p>
					<p><strong>Estudiantes:</strong> %d</p>
					<p><strong>Progreso Promedio:</strong> %.1f%%</p>
				</div>
				
				<p><em>Este proyecto demuestra el uso de structs y métodos en Go para crear un sistema de gestión de cursos.</em></p>
			</div>
		</body>
		</html>
	`, len(goCourse.Topics), len(goCourse.Students), goCourse.GetAverageProgress())
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status": "OK", "message": "Servidor funcionando correctamente", "course": "%s"}`, goCourse.Name)
}

func courseInfoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `
		<!DOCTYPE html>
		<html>
		<head>
			<title>Información del Curso - Go Intermedio</title>
			<style>
				body { font-family: Arial, sans-serif; margin: 40px; background-color: #f5f5f5; }
				.container { max-width: 800px; margin: 0 auto; background: white; padding: 30px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
				.nav { background: #00ADD8; padding: 15px; border-radius: 5px; margin-bottom: 20px; }
				.nav a { color: white; text-decoration: none; margin-right: 20px; }
				.info-box { background: #e8f4fd; padding: 15px; border-radius: 5px; margin: 10px 0; border-left: 4px solid #00ADD8; }
				.topic-list { background: #f0f8ff; padding: 15px; border-radius: 5px; margin: 10px 0; }
			</style>
		</head>
		<body>
			<div class="container">
				<h1>📚 Información del Curso</h1>
				
				<div class="nav">
					<a href="/">🏠 Inicio</a>
					<a href="/course">📚 Información del Curso</a>
					<a href="/course/students">👥 Estudiantes</a>
				</div>
				
				<div class="info-box">
					<pre>%s</pre>
				</div>
				
				<div class="topic-list">
					<h3>📝 Temas del Curso:</h3>
					<p><strong>%s</strong></p>
				</div>
				
				<div class="info-box">
					<h3>➕ Agregar Nuevo Tema:</h3>
					<form action="/course/add-topic" method="GET">
						<input type="text" name="topic" placeholder="Nombre del tema" required style="padding: 8px; width: 300px;">
						<button type="submit" style="padding: 8px 15px; background: #00ADD8; color: white; border: none; border-radius: 3px; cursor: pointer;">Agregar</button>
					</form>
				</div>
			</div>
		</body>
		</html>
	`, goCourse.GetCourseInfo(), goCourse.GetTopicsAsString())
}

func addTopicHandler(w http.ResponseWriter, r *http.Request) {
	topic := r.URL.Query().Get("topic")
	if topic != "" {
		goCourse.AddTopic(topic)
		fmt.Printf("✅ Tema agregado: %s\n", topic)
	}
	
	// Redirigir de vuelta a la información del curso
	http.Redirect(w, r, "/course", http.StatusSeeOther)
}

func studentsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	
	studentsHTML := ""
	for _, student := range goCourse.Students {
		studentsHTML += fmt.Sprintf(`
			<div style="background: #f9f9f9; padding: 15px; margin: 10px 0; border-radius: 5px; border-left: 4px solid #00ADD8;">
				<h4>👤 %s</h4>
				<p><strong>ID:</strong> %d</p>
				<p><strong>Email:</strong> %s</p>
				<p><strong>Progreso:</strong> %.1f%%</p>
				<p><strong>Fecha de Ingreso:</strong> %s</p>
			</div>
		`, student.Name, student.ID, student.Email, student.Progress, student.JoinedAt.Format("02/01/2006"))
	}
	
	fmt.Fprintf(w, `
		<!DOCTYPE html>
		<html>
		<head>
			<title>Estudiantes - Go Intermedio</title>
			<style>
				body { font-family: Arial, sans-serif; margin: 40px; background-color: #f5f5f5; }
				.container { max-width: 800px; margin: 0 auto; background: white; padding: 30px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
				.nav { background: #00ADD8; padding: 15px; border-radius: 5px; margin-bottom: 20px; }
				.nav a { color: white; text-decoration: none; margin-right: 20px; }
				.stats { background: #e8f4fd; padding: 15px; border-radius: 5px; margin: 10px 0; border-left: 4px solid #00ADD8; }
			</style>
		</head>
		<body>
			<div class="container">
				<h1>👥 Estudiantes del Curso</h1>
				
				<div class="nav">
					<a href="/">🏠 Inicio</a>
					<a href="/course">📚 Información del Curso</a>
					<a href="/course/students">👥 Estudiantes</a>
				</div>
				
				<div class="stats">
					<h3>📊 Estadísticas:</h3>
					<p><strong>Total de Estudiantes:</strong> %d</p>
					<p><strong>Progreso Promedio:</strong> %.1f%%</p>
				</div>
				
				<h3>📋 Lista de Estudiantes:</h3>
				%s
				
				<div class="stats">
					<h3>➕ Agregar Nuevo Estudiante:</h3>
					<form action="/course/add-student" method="GET">
						<p><input type="text" name="name" placeholder="Nombre del estudiante" required style="padding: 8px; width: 300px;"></p>
						<p><input type="email" name="email" placeholder="Email del estudiante" required style="padding: 8px; width: 300px;"></p>
						<button type="submit" style="padding: 8px 15px; background: #00ADD8; color: white; border: none; border-radius: 3px; cursor: pointer;">Agregar Estudiante</button>
					</form>
				</div>
			</div>
		</body>
		</html>
	`, len(goCourse.Students), goCourse.GetAverageProgress(), studentsHTML)
}

func addStudentHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	email := r.URL.Query().Get("email")
	
	if name != "" && email != "" {
		// Generar ID único (en un proyecto real usarías una base de datos)
		newID := len(goCourse.Students) + 1
		newStudent := Student{
			ID:       newID,
			Name:     name,
			Email:    email,
			Progress: 0.0,
			JoinedAt: time.Now(),
		}
		
		goCourse.AddStudent(newStudent)
		fmt.Printf("✅ Estudiante agregado: %s (%s)\n", name, email)
	}
	
	// Redirigir de vuelta a la lista de estudiantes
	http.Redirect(w, r, "/course/students", http.StatusSeeOther)
}

func updateProgressHandler(w http.ResponseWriter, r *http.Request) {
	studentIDStr := r.URL.Query().Get("id")
	progressStr := r.URL.Query().Get("progress")
	
	if studentIDStr != "" && progressStr != "" {
		studentID, err1 := strconv.Atoi(studentIDStr)
		progress, err2 := strconv.ParseFloat(progressStr, 64)
		
		if err1 == nil && err2 == nil {
			success := goCourse.UpdateStudentProgress(studentID, progress)
			if success {
				fmt.Printf("✅ Progreso actualizado para estudiante %d: %.1f%%\n", studentID, progress)
			} else {
				fmt.Printf("❌ Error al actualizar progreso para estudiante %d\n", studentID)
			}
		}
	}
	
	// Redirigir de vuelta a la lista de estudiantes
	http.Redirect(w, r, "/course/students", http.StatusSeeOther)
}
