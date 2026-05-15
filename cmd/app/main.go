package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	_ "github.com/lib/pq"

	"github.com/JingolBong/testTask/internal/config"
	"github.com/JingolBong/testTask/internal/db"
	"github.com/JingolBong/testTask/internal/handler"
	"github.com/JingolBong/testTask/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	slog.Info("Запуск микросервиса Log Parser...")

	cfg, err := config.Load()
	if err != nil {
		slog.Error("Ошибка загрузки конфига", slog.String("error", err.Error()))
		os.Exit(1)
	}

	database, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		slog.Error("Не удалось подключиться к БД", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer database.Close()

	if err := database.Ping(); err != nil {
		slog.Error("База данных не отвечает", slog.String("error", err.Error()))
		os.Exit(1)
	}
	slog.Info("Успешное подключение к PostgreSQL")

	storage := db.NewStorage(database)

	logService := service.NewLogService(storage)

	apiHandler := handler.NewHandler(logService)

	router := apiHandler.InitRouter()

	serverAddr := fmt.Sprintf(":%s", cfg.Port)
	slog.Info("Сервер слушает порт", slog.String("port", cfg.Port))

	if err := http.ListenAndServe(serverAddr, router); err != nil {
		slog.Error("Ошибка сервера", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
