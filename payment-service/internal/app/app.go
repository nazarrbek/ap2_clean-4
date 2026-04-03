package app

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"payment-service/internal/repository"
	transporthttp "payment-service/internal/transport/http"
	"payment-service/internal/usecase"
)

type App struct {
	Router *gin.Engine
	DB     *sql.DB
}

func NewApp(db *sql.DB) *App {
	// Composition Root: manual dependency injection
	paymentRepo := repository.NewPostgresPaymentRepository(db)
	paymentUC := usecase.NewPaymentUseCase(paymentRepo)
	handler := transporthttp.NewPaymentHandler(paymentUC)

	router := gin.Default()
	handler.RegisterRoutes(router)

	return &App{Router: router, DB: db}
}
