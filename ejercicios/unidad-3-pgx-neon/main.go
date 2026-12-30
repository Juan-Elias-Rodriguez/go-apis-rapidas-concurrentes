package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Cargar variables de entorno desde .env (si el archivo no existe,
	// se usan las variables que ya estén definidas en el sistema).
	if err := godotenv.Load(); err != nil {
		log.Println("No se encontró .env, se usan las variables del sistema")
	}

	// 2. Obtener DATABASE_URL de las variables de entorno.
	// Nunca se escribe la cadena de conexión directamente en el código.
	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		log.Fatal("falta la variable de entorno DATABASE_URL")
	}

	// Contexto con timeout: si Neon no responde, no nos quedamos colgados.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 3. Crear un pool de conexiones usando pgxpool.
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		log.Fatalf("no se pudo crear el pool: %v", err)
	}

	// 4. Cerrar el pool al finalizar.
	defer pool.Close()

	// 5. Ping para validar que la conexión es funcional y segura.
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("no se pudo conectar a la base de datos: %v", err)
	}

	fmt.Println("Conexión exitosa")
}
