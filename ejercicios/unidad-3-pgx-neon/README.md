# Unidad 3 - Conexión segura a Neon Postgres con pgx v5

Crea un pool de conexiones con `pgxpool`, lee `DATABASE_URL` desde el entorno
(`.env`) y valida la conexión con un `Ping`.

## Cómo correrlo
1. Instalar dependencias (una sola vez): `go mod tidy`
2. Copiar `.env.example` a `.env` y poner la cadena de conexión real de Neon
   (con `sslmode=verify-full`). El `.env` está en `.gitignore`: no se sube a Git.
3. Ejecutar: `go run .`

Salida esperada: `Conexión exitosa`.

## Decisiones
- La cadena de conexión nunca está escrita en el código.
- Contexto con timeout de 10 s: si la base no responde, el programa no se cuelga.
- Si falta `DATABASE_URL` o falla el pool o el `Ping`, el programa termina con un mensaje claro.
