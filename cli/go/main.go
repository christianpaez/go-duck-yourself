package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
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
}
