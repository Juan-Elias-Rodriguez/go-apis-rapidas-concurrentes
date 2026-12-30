package main

import (
	"fmt"
	"log"
	"net/http"
)

// SimpleHandler responde con el mensaje de bienvenida de la API.
func SimpleHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "¡Bienvenido a mi API en Go!")
}

// HealthHandler responde "OK" para indicar que el servicio está vivo.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "OK")
}

func main() {
	// Registro de rutas.
	http.HandleFunc("/", SimpleHandler)
	http.HandleFunc("/health", HealthHandler)

	fmt.Println("Servidor escuchando en http://localhost:8080...")

	// ListenAndServe es bloqueante: solo vuelve si ocurre un error
	// (por ejemplo, si el puerto ya está ocupado).
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
