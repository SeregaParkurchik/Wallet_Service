package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wallet-service/internal/handlers"
	"wallet-service/internal/routes"
	"wallet-service/internal/service"
	"wallet-service/internal/storage"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	dsn := os.Getenv("PG_DSN")
	if dsn == "" {
		log.Fatal("Ошибка: переменная окружения PG_DSN не задана")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Настройка пула с повторными попытками (Retry)
	var dbPool *pgxpool.Pool
	var err error

	log.Println("Ожидание готовности базы данных...")
	for i := 1; i <= 10; i++ {
		dbPool, err = pgxpool.New(ctx, dsn)
		if err == nil {
			err = dbPool.Ping(ctx)
			if err == nil {
				break
			}
		}
		log.Printf("Попытка %d/10 не удалась, ждем...", i)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}
	defer dbPool.Close()
	log.Println("Успешное подключение к базе данных")

	// Сборка слоев приложения
	dbStorage := storage.NewPostgresStorage(dbPool)
	walletService := service.NewWalletService(dbStorage)
	walletHandler := handlers.NewWalletHandler(walletService)
	router := routes.InitRoutes(walletHandler)

	// Настройка и запуск сервера
	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		log.Printf("Сервер запущен на порту %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка сервера: %v", err)
		}
	}()

	// Graceful Shutdown
	<-ctx.Done()
	log.Println("Завершение работы...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Принудительная остановка: %v", err)
	}

	log.Println("Закрываем соединение с БД...")
	dbPool.Close()

	log.Println("Сервер остановлен")
}
