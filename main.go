package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("OrbisFlow HTTP System: Initiating Modules...")

	// Inicia o servidor HTTP em uma Goroutine para não travar o CLI
	go StartServer()

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("OrbisFlow CLI Active - Type 'help' for commands")

	for {
		fmt.Print("OrbisFlow_HTTP> ")
		if scanner.Scan() {
			cmd := scanner.Text()

			switch cmd {
			case "status":
				ShowRAMUsage()
			case "clients":
				ShowClients()
			case "help":
				fmt.Println("Commands: status, clients, logs, exit")
			case "exit":
				fmt.Println("Stopping OrbisFlow HTTP...")
				os.Exit(0)
			default:
				fmt.Println("Command not found. Use 'help'.")
			}
		}
	}
}
