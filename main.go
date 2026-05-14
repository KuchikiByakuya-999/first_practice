package main

import (
	"database/sql"
	"log"
	"mediasec/config"
	"mediasec/db/generated"
	"mediasec/repository"
	"mediasec/service"
	"mediasec/ui"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()
	conn, err := sql.Open("postgres", cfg.DSN)
	if err != nil {
		log.Fatalf("ошибка подключения: %v", err)
	}
	defer conn.Close()

	q := generated.New(conn)

	sourceRepo := repository.NewMediaSourceRepository(q)
	pubRepo := repository.NewPublicationRepository(q)
	incidentRepo := repository.NewIncidentRepository(q)

	verifySvc := service.NewContentVerificationService(sourceRepo, pubRepo, incidentRepo)
	incidentSvc := service.NewIncidentService(incidentRepo)

	console := ui.NewConsoleUI(sourceRepo, pubRepo, verifySvc, incidentSvc)
	console.Run()
}
