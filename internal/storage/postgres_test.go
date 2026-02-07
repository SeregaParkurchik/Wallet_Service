package storage

import (
	"context"
	"sync"
	"testing"
	"time"
	"wallet-service/internal/models"

	"github.com/gofrs/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestPostgres_Integration_Master(t *testing.T) {
	ctx := context.Background()

	// 1. Запуск контейнера
	pgContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:15-alpine"),
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("user"),
		postgres.WithPassword("pass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(10*time.Second)),
	)
	if err != nil {
		t.Fatalf("failed to start container: %s", err)
	}

	t.Cleanup(func() {
		if err := pgContainer.Terminate(ctx); err != nil {
			t.Fatalf("failed to terminate container: %s", err)
		}
	})

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	// 2. Создание таблицы
	_, err = pool.Exec(ctx, `CREATE TABLE wallets (id UUID PRIMARY KEY, balance BIGINT NOT NULL DEFAULT 0);`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewPostgresStorage(pool)

	// --- ТЕСТ 1: Базовый цикл Deposit/Withdraw ---
	t.Run("Deposit and Withdraw Cycle", func(t *testing.T) {
		id, _ := uuid.NewV4()
		_, err := pool.Exec(ctx, "INSERT INTO wallets (id, balance) VALUES ($1, $2)", id, 1000)
		if err != nil {
			t.Fatalf("failed to insert: %v", err)
		}

		// Пополнение
		err = repo.UpdateWalletBalance(ctx, id, 500, models.Deposit)
		if err != nil {
			t.Errorf("expected no error on deposit, got %v", err)
		}

		// Списание
		err = repo.UpdateWalletBalance(ctx, id, 200, models.Withdraw)
		if err != nil {
			t.Errorf("expected no error on withdraw, got %v", err)
		}

		bal, _ := repo.GetBalance(ctx, id.String())
		if bal != 1300 {
			t.Errorf("expected 1300, got %d", bal)
		}
	})

	// --- ТЕСТ 2: Проверка транзакций (Race Condition) ---
	t.Run("Concurrent Withdrawals (Race Condition Test)", func(t *testing.T) {
		id, _ := uuid.NewV4()
		initialBalance := int64(1000)
		withdrawAmount := int64(200)
		// 10 горутин по 200 при балансе 1000. Должно пройти ровно 5.
		numRequests := 10

		_, err := pool.Exec(ctx, "INSERT INTO wallets (id, balance) VALUES ($1, $2)", id, initialBalance)
		if err != nil {
			t.Fatalf("failed to insert: %v", err)
		}

		var wg sync.WaitGroup
		errChan := make(chan error, numRequests)

		for i := 0; i < numRequests; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				err := repo.UpdateWalletBalance(ctx, id, withdrawAmount, models.Withdraw)
				errChan <- err
			}()
		}

		wg.Wait()
		close(errChan)

		successCount := 0
		failCount := 0
		for err := range errChan {
			if err == nil {
				successCount++
			} else {
				failCount++
			}
		}

		finalBalance, _ := repo.GetBalance(ctx, id.String())

		t.Logf("Total requests: %d, Successful: %d, Failed: %d, Final Balance: %d",
			numRequests, successCount, failCount, finalBalance)

		// ПРОВЕРКИ
		if successCount != 5 {
			t.Errorf("Expected exactly 5 successful transactions, got %d", successCount)
		}
		if finalBalance != 0 {
			t.Errorf("Expected final balance 0, got %d", finalBalance)
		}
	})
}
