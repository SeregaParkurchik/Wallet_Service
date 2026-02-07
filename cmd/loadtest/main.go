package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const (
	serverURL   = "http://localhost:8080/api/v1/wallet"
	totalReqs   = 1000
	concurrency = 20
)

// Кошельки из init.sql
var wallets = []string{
	"550e8400-e29b-41d4-a716-446655440000",
	"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
}

func main() {
	fmt.Printf("Начинаем тест: %d запросов в %d потоков на %d кошелька\n", totalReqs, concurrency, len(wallets))

	start := time.Now()
	var wg sync.WaitGroup
	ch := make(chan struct{}, concurrency)

	successCount := 0
	errorCount := 0
	var mu sync.Mutex

	for i := 0; i < totalReqs; i++ {
		wg.Add(1)

		wID := wallets[i%len(wallets)]
		opType := "DEPOSIT"
		if i%3 == 0 {
			opType = "WITHDRAW"
		}

		go func(id string, op string) {
			defer wg.Done()
			ch <- struct{}{}

			payload := map[string]interface{}{
				"walletId":      id,
				"operationType": op,
				"amount":        10,
			}

			body, _ := json.Marshal(payload)
			resp, err := http.Post(serverURL, "application/json", bytes.NewBuffer(body))

			mu.Lock()
			if err == nil && resp.StatusCode == http.StatusOK {
				successCount++
			} else {
				// Если это 400 при WITHDRAW — возможно, кончились деньги, это тоже результат
				errorCount++
			}
			mu.Unlock()

			if resp != nil {
				resp.Body.Close()
			}
			<-ch
		}(wID, opType)
	}

	wg.Wait()
	duration := time.Since(start)

	fmt.Printf("\n--- Итоги теста ---\n")
	fmt.Printf("Время: %v | Успешно: %d ✅ | Ошибок: %d ❌\n", duration, successCount, errorCount)
	fmt.Printf("Средний RPS: %.2f\n", float64(totalReqs)/duration.Seconds())
	fmt.Println("-------------------")
}
