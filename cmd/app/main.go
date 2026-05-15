package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	// Обязательный анонимный импорт драйвера PostgreSQL!
	_ "github.com/lib/pq"

	// ЗАМЕНИ "github.com/JingolBong/testTask" НА РЕАЛЬНОЕ ИМЯ ТВОЕГО МОДУЛЯ (ИЗ go.mod)
	"github.com/JingolBong/testTask/internal/config"
	"github.com/JingolBong/testTask/internal/db"
	"github.com/JingolBong/testTask/internal/handler"
	"github.com/JingolBong/testTask/internal/service"
)

func main() {
	// 1. Настройка структурного логгера (требование из ТЗ)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	slog.Info("Запуск микросервиса Log Parser...")

	// 2. Загрузка конфигурации из .env / окружения
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Ошибка загрузки конфига", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// 3. Подключение к PostgreSQL
	database, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		slog.Error("Не удалось подключиться к БД", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer database.Close()

	// Проверяем, что база реально жива (ping)
	if err := database.Ping(); err != nil {
		slog.Error("База данных не отвечает", slog.String("error", err.Error()))
		os.Exit(1)
	}
	slog.Info("Успешное подключение к PostgreSQL")

	// 4. Инициализация слоев (Dependency Injection)
	// Создаем хранилище (у тебя папка db)
	storage := db.NewStorage(database)

	// Создаем бизнес-логику, передавая ей хранилище
	logService := service.NewLogService(storage)

	// Создаем HTTP-хендлеры, передавая им сервис
	apiHandler := handler.NewHandler(logService)

	// 5. Настройка роутера (ServeMux из Go 1.22)
	router := apiHandler.InitRouter()

	// 6. Запуск HTTP-сервера
	serverAddr := fmt.Sprintf(":%s", cfg.Port)
	slog.Info("Сервер слушает порт", slog.String("port", cfg.Port))

	if err := http.ListenAndServe(serverAddr, router); err != nil {
		slog.Error("Ошибка сервера", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
