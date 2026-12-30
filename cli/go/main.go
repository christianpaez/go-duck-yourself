package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func main() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	go func() {
		<-signals
		fmt.Println("Interrupted by user, exiting...")
		os.Exit(130)
	}()

	verbose := flag.Bool("verbose", false, "Enable verbose output")
	help := flag.Bool("help", false, "Show help")

	flag.Parse()

	if *help {
		flag.Usage()
		os.Exit(0)
	}

	args := flag.Args()

	appEnv := os.Getenv("APP_ENV")

	if appEnv == "" {
		appEnv = "not set"
	}

	fmt.Println("\nCLI config...")
	fmt.Printf("Arguments: %v\n", args)
	fmt.Printf("Verbose: %t\n", *verbose)
	fmt.Printf("Environment: %s\n", appEnv)

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("\nUser input")
	fmt.Println("Enter your name:")

	if !scanner.Scan() {
		fmt.Println("Failed to read input, exiting...")
		os.Exit(1)
	}

	name := strings.TrimSpace(scanner.Text())

	if name == "" {
		fmt.Println("Invalid input, exiting...")
		os.Exit(1)
	}

	fmt.Printf("Hello %s\n", strings.ToUpper(name[:1])+name[1:])

	fmt.Println("\nMultiple choice")
	choices := []string{"Ruby", "Golang", "Lua", "Clang"}

	for index, choice := range choices {
		fmt.Printf("%d. %s\n", index+1, choice)
	}
	fmt.Print("> ")

	if !scanner.Scan() {
		fmt.Println("Failed to read input, exiting...")
		os.Exit(1)
	}

	selection, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))

	if err != nil || selection < 1 || selection > len(choices) {
		fmt.Println("Invalid selection, exiting...")
		os.Exit(1)
	}

	fmt.Printf("Selection -> %s\n", choices[selection-1])

	fmt.Println("\nConfirmation")

	fmt.Println("Do you want to continue(y/n)?:")

	if !scanner.Scan() {
		fmt.Println("Failed to read input, exiting...")
		os.Exit(1)
	}

	answer := strings.ToLower(strings.TrimSpace(scanner.Text()))

	if answer == "y" || answer == "yes" {
		for i := 0; i <= 10; i++ {
			fmt.Printf("\rProgress: %d%%", (i * 10))
			time.Sleep(300 * time.Millisecond)
		}
		fmt.Println("\nFinished")
	} else {
		fmt.Println("Exiting...")
		os.Exit(1)
	}
}
