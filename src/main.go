package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("🚀 Iniciando Curso de Go Intermedio...")
	
	// Configurar rutas
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/health", healthHandler)
	
	// Iniciar servidor
	port := ":8080"
	fmt.Printf("🌐 Servidor iniciado en http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, `
		<!DOCTYPE html>
		<html>
		<head>
			<title>Curso de Go Intermedio</title>
			<style>
				body { font-family: Arial, sans-serif; margin: 40px; }
				h1 { color: #00ADD8; }
				.container { max-width: 800px; margin: 0 auto; }
			</style>
		</head>
		<body>
			<div class="container">
				<h1>🐹 Bienvenido al Curso de Go Intermedio</h1>
				<p>Este es tu primer proyecto en Go con un servidor web básico.</p>
				<p><a href="/health">Verificar estado del servidor</a></p>
			</div>
		</body>
		</html>
	`)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status": "OK", "message": "Servidor funcionando correctamente"}`)
}
