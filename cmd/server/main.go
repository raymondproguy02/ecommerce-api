package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"ecommerce-api/internal/auth"
	"ecommerce-api/internal/db"
	"ecommerce-api/internal/handler"
	"ecommerce-api/internal/repository"
	"ecommerce-api/internal/service"
)

func main() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "postgres://ecommerce:ecommerce@localhost:5432/ecommerce?sslmode=disable"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET must be set — refusing to start with no secret configured")
	}

	conn, err := db.Connect(db.DefaultConfig(dsn))
	if err != nil {
		log.Fatalf("connecting to database: %v", err)
	}
	defer conn.Close()

	issuer, err := auth.NewTokenIssuer(jwtSecret, time.Hour)
	if err != nil {
		log.Fatalf("configuring token issuer: %v", err)
	}

	userRepo := repository.NewPostgresUserRepository(conn)
	userSvc := service.NewUserService(userRepo, issuer)

	orderReader := repository.NewPostgresOrderRepository(conn)
	orderSvc := service.NewOrderService(conn, orderReader)

	productRepo := repository.NewPostgresProductRepository(conn)
	productSvc := service.NewProductService(productRepo)

	authHandler := handler.NewAuthHandler(userSvc)
	meHandler := handler.NewMeHandler()
	orderHandler := handler.NewOrderHandler(orderSvc)
	productHandler := handler.NewProductHandler(productSvc)
	authMiddleware := auth.Middleware(issuer)

	mux := http.NewServeMux()
	authHandler.RegisterRoutes(mux)
	meHandler.RegisterRoutes(mux, authMiddleware)
	orderHandler.RegisterRoutes(mux, authMiddleware)
	productHandler.RegisterRoutes(mux, authMiddleware)

	addr := ":8080"
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
