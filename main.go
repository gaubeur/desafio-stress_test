package main

import (
	"flag"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Report struct {
	mu               sync.Mutex
	TotalRequests    int
	TotalTime        time.Duration
	Status200Count   int
	OtherStatusCodes map[string]int
}

func main() {
	// 1. Entrada de Parâmetros via CLI
	url := flag.String("url", "http://google.com", "URL do serviço a ser testado")
	requests := flag.Int("requests", 1000, "Número total de requests")
	concurrency := flag.Int("concurrency", 10, "Número de chamadas simultâneas")
	flag.Parse()

	if *url == "" || *requests == 0 || *concurrency == 0 {
		fmt.Println("Parâmetros ausentes. Use --help para ver as opções.")
		flag.PrintDefaults()
		return
	}

	fmt.Printf("Iniciando o Stress test para a URL: %s\n", *url)
	fmt.Printf("Total de Requests: %d\n", *requests)
	fmt.Printf("Concorrência: %d\n", *concurrency)
	fmt.Println("----------------------------------------")

	// 2. Execução do Teste
	report := &Report{
		TotalRequests:    *requests,
		OtherStatusCodes: make(map[string]int),
	}
	var wg sync.WaitGroup
	requestChannel := make(chan struct{}, *concurrency) // neste ponto definimos o total de channels com base no parametro de concorrência

	startTime := time.Now()

	for i := 0; i < *requests; i++ {
		wg.Add(1)
		requestChannel <- struct{}{}

		go func() {
			defer wg.Done()
			defer func() { <-requestChannel }()

			resp, err := http.Get(*url)
			if err != nil {
				// Trata erros de requisição (por exemplo, falha de conexão)
				report.mu.Lock()
				report.OtherStatusCodes["Network Error"]++
				report.mu.Unlock()
				return
			}
			defer resp.Body.Close()

			report.mu.Lock()
			if resp.StatusCode == http.StatusOK {
				report.Status200Count++
			} else {
				statusText := fmt.Sprintf("%d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
				report.OtherStatusCodes[statusText]++
			}
			report.mu.Unlock()
		}()
	}

	wg.Wait()
	report.TotalTime = time.Since(startTime)

	// 3. Geração de Relatório
	fmt.Println("\n--- Relatório Final ---")
	fmt.Printf("Tempo Total Gasto na Execução: %v\n", report.TotalTime.Truncate(time.Millisecond))
	fmt.Printf("Quantidade Total de Requests Realizados: %d\n", report.TotalRequests)
	fmt.Printf("Quantidade de Requests com Status HTTP 200: %d\n", report.Status200Count)
	fmt.Println("Distribuição de Outros Códigos de Status HTTP:")
	for code, count := range report.OtherStatusCodes {
		fmt.Printf("  - %s: %d\n", code, count)
	}
}
