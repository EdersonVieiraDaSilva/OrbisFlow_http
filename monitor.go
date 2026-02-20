package main

import (
	"fmt"
	"os"
	"runtime"
	"time"
)

type ClientSession struct {
	IP        string
	Path      string
	Timestamp string
}

var ActiveClients []ClientSession

func LogToFile(message string) {
	f, err := os.OpenFile("orbisflow_http.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(fmt.Sprintf("[%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), message))
}

func ShowRAMUsage() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("\n[STATUS] RAM: %v MiB | Goroutines: %v\n", m.Alloc/1024/1024, runtime.NumGoroutine())
}

func ShowClients() {
	fmt.Println("\n--- Últimos Acessos HTTP ---")
	if len(ActiveClients) == 0 {
		fmt.Println("Nenhum acesso registrado.")
		return
	}
	for _, c := range ActiveClients {
		fmt.Printf("[%s] Cliente: %s -> Requisitou: %s\n", c.Timestamp, c.IP, c.Path)
	}
}
