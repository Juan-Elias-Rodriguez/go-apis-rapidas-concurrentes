# Notas del workshop: APIs Rápidas y Concurrentes con Go

Workshop de Coderhouse, completado el 30 de diciembre de 2026. El certificado está en [`certificado/`](certificado/Certificado_APIs_Rapidas_y_Concurrentes_con_Go_2026.pdf).

## Qué se construyó

| Entrega | Qué se hizo | Nota de Ticher |
|---|---|---|
| Unidad 2 | Servidor HTTP básico con `net/http` ([`ejercicios/unidad-2-net-http`](ejercicios/unidad-2-net-http)) | 98 % |
| Unidad 3 | Conexión segura a Neon Postgres con pgx v5 ([`ejercicios/unidad-3-pgx-neon`](ejercicios/unidad-3-pgx-neon)) | 92 % |
| Pre-entrega 1 | API con errores idiomáticos y configuración por entorno ([repo](https://github.com/Juan-Elias-Rodriguez/api-go-config-entorno)) | 80 % (Aprobada) |
| Módulo 2, Unidad 1 | Concurrencia con goroutines y channels ([`ejercicios/modulo2-unidad-1-goroutines`](ejercicios/modulo2-unidad-1-goroutines)) | 95 % |
| Pre-entrega 2 | API de tareas con Neon, Docker multietapa y compose ([repo](https://github.com/Juan-Elias-Rodriguez/api-go-tareas)) | 99 % (Aprobada) |
| Proyecto final | API REST concurrente con `pgxpool`, Neon y Docker ([repo](https://github.com/Juan-Elias-Rodriguez/api-go-final)) | 74 % (Aprobada) |

## Qué se aprendió

- **Idioma de Go:** manejo explícito de errores con `if err != nil`, errores centinela y estructura por capas (`cmd`, `internal/config`, `models`, `repository`, `handlers`, `middleware`).
- **net/http:** `ServeMux` con patrones de método y ruta (Go 1.22), middleware de logging y recovery, y apagado ordenado con `signal.NotifyContext` y `Shutdown`.
- **Postgres con pgx v5:** `pgxpool`, conexión segura con `sslmode=verify-full`, y `context.Context` en todas las consultas.
- **Concurrencia:** goroutines, canales con búfer, cancelación cooperativa con contexto derivado y espera de todas las goroutines para no dejar fugas.
- **Producción:** Dockerfile multietapa con usuario sin privilegios, Docker Compose, migraciones SQL en lugar de crear tablas desde el código, y configuración por variables de entorno.
- **Pruebas:** tests con interfaz y doble de prueba para los handlers, tests de integración contra una base real y `go test -race`.

## Qué quedó pendiente (sugerencias de Ticher)

- Agregar `ReadTimeout`, `WriteTimeout` e `IdleTimeout` al servidor HTTP.
- Justificar en el reporte por qué el endpoint concurrente se beneficia del paralelismo.
- Correr los tests de integración con `TEST_DB_URL` en cada entrega.
- Hacer más explícita la escritura de resultados desde varias goroutines.

## Uso de IA

El proyecto se desarrolló con ayuda de Claude (asistente de IA de Anthropic): escribió el código, corrió las pruebas y redactó la documentación. La base en Neon, las ejecuciones con Docker en mi computadora y las entregas las hice yo.
