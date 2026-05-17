package main

import (
	"log"
	"net/http"

	"github.com/datmedevil17/gopher-uptime/internal/config"
	"github.com/datmedevil17/gopher-uptime/internal/database"
	"github.com/datmedevil17/gopher-uptime/internal/handlers/network"
	"github.com/datmedevil17/gopher-uptime/internal/handlers/user"
	"github.com/datmedevil17/gopher-uptime/internal/handlers/website"
	"github.com/datmedevil17/gopher-uptime/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/streadway/amqp"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	rabbitConn, err := amqp.Dial(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("failed to connect rabbitmq: %v", err)
	}
	defer rabbitConn.Close()

	rabbitChannel, err := rabbitConn.Channel()
	if err != nil {
		log.Fatalf("failed to open rabbitmq channel: %v", err)
	}
	defer rabbitChannel.Close()

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "uptime-monitor-api",
		})
	})

	api := router.Group("/api/v1")

	networkHandler := network.NewHandler(cfg.SolanaRPCURL)
	api.GET("/network/latest-blockhash", networkHandler.GetLatestBlockhash)

	userHandler := user.NewHandler(db, rabbitChannel, cfg)
	api.POST("/auth/signup", userHandler.Signup)
	api.POST("/auth/login", userHandler.Login)
	api.POST("/payout/:validatorId", userHandler.RequestPayout)
	api.GET("/validator/:validatorId/balance", userHandler.GetValidatorBalance)

	authenticated := api.Group("/")
	authenticated.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	websiteHandler := website.NewHandler(db)
	authenticated.POST("/website", websiteHandler.CreateWebsite)
	authenticated.GET("/websites", websiteHandler.GetWebsites)
	authenticated.GET("/website/status", websiteHandler.GetWebsiteStatus)
	authenticated.DELETE("/website", websiteHandler.DeleteWebsite)

	log.Printf("API server listening on :%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("api server stopped: %v", err)
	}
}
