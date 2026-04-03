package app

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"order-service/internal/repository"
	transporthttp "order-service/internal/transport/http"
	"order-service/internal/usecase"
)

type App struct {
	Router *gin.Engine
	DB     *sql.DB
}

func NewApp(db *sql.DB, paymentBaseURL string) *App {
	// Composition Root: manual dependency injection
	orderRepo := repository.NewPostgresOrderRepository(db)

	httpClient := &http.Client{
		Timeout: 2 * time.Second, // Required: max 2 seconds timeout
	}
	paymentClient := transporthttp.NewPaymentHTTPClient(httpClient, paymentBaseURL)

	orderUC := usecase.NewOrderUseCase(orderRepo, paymentClient)
	handler := transporthttp.NewOrderHandler(orderUC)

	router := gin.Default()
	handler.RegisterRoutes(router)

	return &App{Router: router, DB: db}
}
