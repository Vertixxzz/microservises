package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/ap2/order-service/internal/client"
	"github.com/ap2/order-service/internal/repository"
	handler "github.com/ap2/order-service/internal/transport/http"
	"github.com/ap2/order-service/internal/usecase"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	dsn := "postgres://postgres:123@localhost:5432/postgres?sslmode=disable"
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}
	log.Println("[order-service] connected to database")

	httpClient := &http.Client{Timeout: 2 * time.Second}

	paymentServiceURL := getEnv("PAYMENT_SERVICE_URL", "http://localhost:8081")

	orderRepo := repository.NewPostgresOrderRepository(db)
	paymentClient := client.NewHTTPPaymentClient(paymentServiceURL, httpClient)

	orderUseCase := usecase.NewOrderUseCase(orderRepo, paymentClient)

	h := handler.NewHandler(orderUseCase)

	r := gin.Default()
	h.RegisterRoutes(r)

	port := getEnv("PORT", "8080")
	log.Printf("[order-service] starting on :%s", port)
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
