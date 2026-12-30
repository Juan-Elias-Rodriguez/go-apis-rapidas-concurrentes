package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"time"
)

// simulateFetch simula una consulta lenta a un servicio externo:
// espera 1 segundo y publica en el canal de dónde vino el resultado.
func simulateFetch(source string, results chan<- string) {
	time.Sleep(1 * time.Second)
	results <- "Datos de " + source
}

// AggregateHandler consulta dos servicios en paralelo y devuelve ambos
// resultados en un único JSON.
func AggregateHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// 1. Canal de tipo string.
	results := make(chan string)

	// 2. Dos goroutines que se ejecutan al mismo tiempo.
	go simulateFetch("Servicio A", results)
	go simulateFetch("Servicio B", results)

	// 3. Recibir ambos resultados (cada recepción bloquea hasta que llega uno).
	items := make([]string, 0, 2)
	for i := 0; i < 2; i++ {
		items = append(items, <-results)
	}
	// El orden de llegada no está garantizado: se ordena para que la
	// respuesta sea siempre la misma.
	sort.Strings(items)

	// 4. Armar la respuesta y enviarla como JSON.
	response := map[string]interface{}{
		"status": "success",
		"items":  items,
		"took":   time.Since(start).String(),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("error al escribir la respuesta: %v", err)
	}
}

func main() {
	http.HandleFunc("/aggregate", AggregateHandler)

	log.Println("Servidor escuchando en http://localhost:8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
