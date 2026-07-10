package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"

	siteverification "github.com/Westar35/dns-check-service/cmd/site_verification"
)

func main() {
	// Подхватываем .env для локального запуска (go run). Ошибку игнорируем намеренно:
	// в проде/докере файла .env нет, переменные приходят из окружения оркестратора.
	// godotenv не перезаписывает уже выставленные переменные — значения из
	// docker-compose (environment) имеют приоритет над .env.
	_ = godotenv.Load()

	if err := siteverification.Execute(context.Background()); err != nil {
		log.Fatal(err)
	}
}
