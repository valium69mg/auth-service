package main

import (
	"log"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/valium69mg/auth-service/db"
	"github.com/valium69mg/auth-service/handlers"
	"github.com/valium69mg/auth-service/repository"
	"github.com/valium69mg/auth-service/service"
)

func main() {
	initEnv()

	dbPool := getDB()
	defer dbPool.Close()

	r := gin.New()
	r.Use(gin.Recovery())

	// read JWT config from env
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is not set")
	}

	expirationStr := os.Getenv("JWT_EXPIRATION_MINUTES")
	if expirationStr == "" {
		expirationStr = "15" // default 15 minutes
	}
	expirationMinutes, err := strconv.Atoi(expirationStr)
	if err != nil {
		log.Fatal("invalid JWT_EXPIRATION_MINUTES")
	}

	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "my-api"
	}

	// users
	userRepo := repository.NewUserRepository(dbPool)
	userService := service.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)
	userHandler.RegisterRoutes(r)

	// auth
	refreshTokenRepo := repository.NewRefreshTokenRepository(dbPool)
	refreshTokenService := service.NewRefreshTokenService(refreshTokenRepo, expirationMinutes) // 7 days
	jwtService := service.NewJwtService(jwtSecret, expirationMinutes, issuer)
	authService := service.NewAuthService(jwtService, refreshTokenService, userService)
	authHandler := handlers.NewAuthHandler(authService)
	authHandler.RegisterRoutes(r)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.Run()
}

func initEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, relying on env variables")
	}
}

func getDB() *pgxpool.Pool {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	dbPool, err := db.NewDBPool(databaseURL)
	if err != nil {
		log.Fatal(err)
	}

	return dbPool
}
