package main

import (
	"fmt"
	"os"

	"syswatch/internal/status"
)

const appName = "syswatch"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "status":
			if err := status.Print(); err != nil {
				fmt.Fprintln(os.Stderr, "syswatch:", err)
				os.Exit(1)
			}
			return
		case "version":
			fmt.Println(appName + " dev")
			return
		case "help", "-h", "--help":
			printHelp()
			return
		}
	}

	printWelcome()
}

func printWelcome() {
	fmt.Println("syswatch - cross-platform system health for your terminal")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  syswatch status      Show current CPU, memory, load, and uptime")
	fmt.Println("  syswatch version     Print version information")
	fmt.Println("  syswatch help        Show help")
}

func printHelp() {
	fmt.Println("syswatch - Linux system health dashboard")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  syswatch             Start the terminal dashboard")
	fmt.Println("  syswatch status      Print a one-shot system summary")
	fmt.Println("  syswatch version     Print version information")
}
