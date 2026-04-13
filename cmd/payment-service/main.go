package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"

	paymentrepo "github.com/ap2/order-service/internal/payment/repository"
	handler "github.com/ap2/order-service/internal/payment/transport/http"
	paymentusecase "github.com/ap2/order-service/internal/payment/usecase"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	dsn := getEnv("DB_DSN", "postgres://postgres:123@localhost:5432/postgres?sslmode=disable")
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}
	log.Println("[payment-service] connected to database")

	repo := paymentrepo.NewPostgresPaymentRepository(db)
	uc := paymentusecase.NewPaymentUseCase(repo, getEnvAsInt64("PAYMENT_DECLINE_THRESHOLD", 100000))
	h := handler.NewHandler(uc)

	r := gin.Default()
	h.RegisterRoutes(r)

	port := getEnv("PAYMENT_PORT", getEnv("PORT", "8081"))
	log.Printf("[payment-service] starting on :%s", port)
	if err := r.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("run server: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvAsInt64(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}
