package main

import (
	"os"
	"subscriptions/models"
	"subscriptions/storage"
	"subscriptions/handlers"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"github.com/swaggo/fiber-swagger"
	_ "subscriptions/docs"
)

// @title API Подписок
// @version 1.0
// @description Rest-сервис для агрегации данных об онлайн-подписках.
// @host localhost:8080
// @BasePath /api
func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	err := godotenv.Load(".env")
	if err != nil {
		logger.Fatal("Ошибка загрузки файла .env", zap.Error(err))
	}
	config := &storage.Config{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		DBName:   os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
	}
	db, err := storage.NewConnection(config)
	if err != nil {
		logger.Fatal("Ошибка подключения к базе данных", zap.Error(err))
	}
	r := handlers.Repository{DB: db}
	err = models.MigrateSubs(db)
	if err != nil {
		logger.Fatal("Ошибка миграции базы данных", zap.Error(err))
	}
	logger.Info("Запуск сервера...", zap.String("port", "8080"))
	app := fiber.New()

	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	r.SetupRoutes(app)

	if err := app.Listen(":8080"); err != nil {
		logger.Error("Ошибка запуска сервера", zap.Error(err))
	}
}
