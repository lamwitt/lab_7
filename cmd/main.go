// @title           Books API
// @version         1.0
// @description     REST API для управления каталогом книг с JWT-аутентификацией, OAuth 2.0 (Yandex) и хранением файлов в MinIO.
// @host            localhost:4200
// @BasePath        /

// @securityDefinitions.apikey  CookieAuth
// @in                          cookie
// @name                        access_token
// @description                 HttpOnly cookie с access-токеном. Установите через POST /auth/login, затем браузер будет отправлять его автоматически.

package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	ginSwagger "github.com/swaggo/gin-swagger"
	swaggerFiles "github.com/swaggo/files"

	_ "books-api/docs"
	"books-api/internal/cache"
	"books-api/internal/config"
	"books-api/internal/controller"
	"books-api/internal/database"
	"books-api/internal/repository"
	"books-api/internal/service"
	"books-api/internal/storage"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	if err := database.CreateIndexes(db); err != nil {
		log.Fatalf("Failed to create indexes: %v", err)
	}

	cacheSvc := cache.NewCacheService(cfg)

	minioStore, err := storage.NewMinioStorage(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MinIO: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewTokenRepository(db)
	bookRepo := repository.NewBookRepository(db)
	fileRepo := repository.NewFileRepository(db)

	authSvc := service.NewAuthService(userRepo, tokenRepo, cfg, cacheSvc)
	bookSvc := service.NewBookService(bookRepo, cacheSvc, cfg)
	fileSvc := service.NewFileService(fileRepo, minioStore, cacheSvc, cfg)
	profileSvc := service.NewProfileService(userRepo, fileSvc, cacheSvc)

	authCtrl := controller.NewAuthController(authSvc, cfg)
	bookCtrl := controller.NewBookController(bookSvc, authSvc)
	fileCtrl := controller.NewFileController(fileSvc, authSvc)
	profileCtrl := controller.NewProfileController(profileSvc, authSvc)

	r := gin.Default()
	controller.RegisterFrontendRoutes(r)
	authCtrl.RegisterRoutes(r)
	bookCtrl.RegisterRoutes(r)
	fileCtrl.RegisterRoutes(r)
	profileCtrl.RegisterRoutes(r)

	if cfg.SwaggerEnabled {
		r.GET("/api/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		log.Println("Swagger UI available at http://localhost:" + cfg.Port + "/api/docs/index.html")
	}

	log.Printf("Server starting on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
