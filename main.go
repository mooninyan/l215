package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

func main() {
	// Настраиваем обработку сигналов для Ctrl+C
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM) // Listen for Ctrl+C and termination signals

	go func() {
		for sig := range c {
			if sig == os.Interrupt {
				// Обрабатываем Ctrl+C: прерываем текущую команду, но не выходим из оболочки.
				fmt.Println("\nminishell> Ctrl+C received. Command interrupted (if any).")
			}
		}
	}()

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("minishell> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			if err.Error() == "EOF" { // Ctrl+D
				fmt.Println("Exiting minishell.")
				os.Exit(0)
			}
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			continue
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		ExecuteCommand(input)
	}
}
