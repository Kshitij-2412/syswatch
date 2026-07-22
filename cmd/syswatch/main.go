package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/Kshitij-2412/syswatch/internal/processes"
	"github.com/Kshitij-2412/syswatch/internal/status"
)

const appName = "syswatch"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "status":
			if err := runStatus(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, "syswatch:", err)
				os.Exit(1)
			}
			return
		case "processes", "ps":
			if err := runProcesses(os.Args[2:]); err != nil {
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

func runStatus(args []string) error {
	for _, arg := range args {
		switch arg {
		case "--watch", "-w":
			return status.Watch(2 * time.Second)
		case "help", "-h", "--help":
			printStatusHelp()
			return nil
		default:
			return fmt.Errorf("unknown status option %q", arg)
		}
	}

	return status.Print()
}

func runProcesses(args []string) error {
	options := processes.Options{SortBy: "memory", Limit: 10}
	watch := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--sort":
			if i+1 >= len(args) {
				return fmt.Errorf("--sort needs cpu or memory")
			}
			i++
			if args[i] != "cpu" && args[i] != "memory" {
				return fmt.Errorf("--sort must be cpu or memory")
			}
			options.SortBy = args[i]
		case "--limit":
			if i+1 >= len(args) {
				return fmt.Errorf("--limit needs a number")
			}
			i++
			limit, err := strconv.Atoi(args[i])
			if err != nil || limit <= 0 {
				return fmt.Errorf("--limit must be a positive number")
			}
			options.Limit = limit
		case "--watch", "-w":
			watch = true
		case "help", "-h", "--help":
			printProcessesHelp()
			return nil
		default:
			return fmt.Errorf("unknown processes option %q", args[i])
		}
	}

	if watch {
		return processes.Watch(options, 2*time.Second)
	}

	return processes.Print(options)
}

func printWelcome() {
	printHelp()
}

func printHelp() {
	fmt.Println("syswatch - cross-platform system health for your terminal")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  syswatch <command> [options]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  status       Show CPU, memory, disk, load, and uptime")
	fmt.Println("  processes    Show top processes by CPU or memory")
	fmt.Println("  ps           Alias for processes")
	fmt.Println("  version      Print version information")
	fmt.Println("  help         Show this help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  syswatch status")
	fmt.Println("  syswatch status --watch")
	fmt.Println("  syswatch processes --sort cpu --limit 15")
	fmt.Println("  syswatch ps --sort memory --limit 5 --watch")
	fmt.Println()
	fmt.Println("Run `syswatch <command> --help` for command-specific options.")
}

func printStatusHelp() {
	fmt.Println("syswatch status - system health summary")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  syswatch status [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -w, --watch    Refresh the same status view every 2 seconds")
	fmt.Println("  -h, --help     Show status help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  syswatch status")
	fmt.Println("  syswatch status --watch")
}

func printProcessesHelp() {
	fmt.Println("syswatch processes - top process usage")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  syswatch processes [options]")
	fmt.Println("  syswatch ps [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --sort cpu|memory    Sort by CPU or memory usage (default: memory)")
	fmt.Println("  --limit <number>     Number of processes to show (default: 10)")
	fmt.Println("  -w, --watch          Refresh the same process view every 2 seconds")
	fmt.Println("  -h, --help           Show processes help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  syswatch processes")
	fmt.Println("  syswatch processes --sort cpu")
	fmt.Println("  syswatch processes --sort memory --limit 15")
	fmt.Println("  syswatch ps --sort cpu --limit 5 --watch")
}
