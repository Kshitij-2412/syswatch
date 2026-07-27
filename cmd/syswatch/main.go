package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/Kshitij-2412/syswatch/internal/docker"
	"github.com/Kshitij-2412/syswatch/internal/doctor"
	"github.com/Kshitij-2412/syswatch/internal/explain"
	"github.com/Kshitij-2412/syswatch/internal/network"
	"github.com/Kshitij-2412/syswatch/internal/processes"
	"github.com/Kshitij-2412/syswatch/internal/status"
	"github.com/Kshitij-2412/syswatch/internal/systemd"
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
		case "network", "net":
			if err := runNetwork(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, "syswatch:", err)
				os.Exit(1)
			}
			return
		case "doctor", "doc":
			if err := runDoctor(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, "syswatch:", err)
				os.Exit(1)
			}
			return
		case "systemd", "services":
			if err := runSystemd(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, "syswatch:", err)
				os.Exit(1)
			}
			return
		case "docker", "containers":
			if err := runDocker(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, "syswatch:", err)
				os.Exit(1)
			}
			return
		case "explain":
			if err := runExplain(os.Args[2:]); err != nil {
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

func runNetwork(args []string) error {
	options := network.Options{}
	watch := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--interface", "-i":
			if i+1 >= len(args) {
				return fmt.Errorf("--interface needs an interface name")
			}
			i++
			options.Interface = args[i]
		case "--watch", "-w":
			watch = true
		case "help", "-h", "--help":
			printNetworkHelp()
			return nil
		default:
			return fmt.Errorf("unknown network option %q", args[i])
		}
	}

	if watch {
		return network.Watch(options, 2*time.Second)
	}

	return network.Print(options)
}

func runDoctor(args []string) error {
	watch := false

	for _, arg := range args {
		switch arg {
		case "--watch", "-w":
			watch = true
		case "help", "-h", "--help":
			printDoctorHelp()
			return nil
		default:
			return fmt.Errorf("unknown doctor option %q", arg)
		}
	}

	if watch {
		return doctor.Watch(2 * time.Second)
	}

	return doctor.Print()
}

func runSystemd(args []string) error {
	options := systemd.Options{Limit: 20}
	watch := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--failed":
			options.FailedOnly = true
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
			printSystemdHelp()
			return nil
		default:
			return fmt.Errorf("unknown systemd option %q", args[i])
		}
	}

	if watch {
		return systemd.Watch(options, 2*time.Second)
	}

	return systemd.Print(options)
}

func runDocker(args []string) error {
	options := docker.Options{SortBy: "cpu", Limit: 10}
	watch := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--sort":
			if i+1 >= len(args) {
				return fmt.Errorf("--sort needs cpu, memory, or name")
			}
			i++
			if args[i] != "cpu" && args[i] != "memory" && args[i] != "name" {
				return fmt.Errorf("--sort must be cpu, memory, or name")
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
			printDockerHelp()
			return nil
		default:
			return fmt.Errorf("unknown docker option %q", args[i])
		}
	}

	if watch {
		return docker.Watch(options, 2*time.Second)
	}

	return docker.Print(options)
}

func runExplain(args []string) error {
	if len(args) == 0 {
		return explain.Print("")
	}
	if len(args) > 1 {
		return fmt.Errorf("explain accepts at most one topic")
	}

	switch args[0] {
	case "help", "-h", "--help":
		printExplainHelp()
		return nil
	default:
		return explain.Print(args[0])
	}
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
	fmt.Println("  network      Show network interface traffic")
	fmt.Println("  net          Alias for network")
	fmt.Println("  doctor       Show health signals and next steps")
	fmt.Println("  doc          Alias for doctor")
	fmt.Println("  systemd      Show Linux systemd service state")
	fmt.Println("  services     Alias for systemd")
	fmt.Println("  docker       Show running container resource usage")
	fmt.Println("  containers   Alias for docker")
	fmt.Println("  explain      Explain metrics, sources, and how to read them")
	fmt.Println("  version      Print version information")
	fmt.Println("  help         Show this help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  syswatch status")
	fmt.Println("  syswatch status --watch")
	fmt.Println("  syswatch processes --sort cpu --limit 15")
	fmt.Println("  syswatch ps --sort memory --limit 5 --watch")
	fmt.Println("  syswatch network --watch")
	fmt.Println("  syswatch net --interface en0")
	fmt.Println("  syswatch doctor")
	fmt.Println("  syswatch doctor --watch")
	fmt.Println("  syswatch systemd --failed")
	fmt.Println("  syswatch docker --sort cpu --watch")
	fmt.Println("  syswatch explain systemd")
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

func printNetworkHelp() {
	fmt.Println("syswatch network - network interface traffic")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  syswatch network [options]")
	fmt.Println("  syswatch net [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -i, --interface <name>    Show one interface only, for example en0 or eth0")
	fmt.Println("  -w, --watch               Refresh the same network view every 2 seconds")
	fmt.Println("  -h, --help                Show network help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  syswatch network")
	fmt.Println("  syswatch network --watch")
	fmt.Println("  syswatch network --interface en0")
	fmt.Println("  syswatch net -i eth0 -w")
}

func printDoctorHelp() {
	fmt.Println("syswatch doctor - health signals and next steps")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  syswatch doctor [options]")
	fmt.Println("  syswatch doc [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -w, --watch    Refresh the same doctor view every 2 seconds")
	fmt.Println("  -h, --help     Show doctor help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  syswatch doctor")
	fmt.Println("  syswatch doctor --watch")
	fmt.Println("  syswatch explain load")
}

func printSystemdHelp() {
	fmt.Println("syswatch systemd - Linux service state")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  syswatch systemd [options]")
	fmt.Println("  syswatch services [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --failed          Show failed services only")
	fmt.Println("  --limit <number>  Number of services to show (default: 20)")
	fmt.Println("  -w, --watch       Refresh the same systemd view every 2 seconds")
	fmt.Println("  -h, --help        Show systemd help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  syswatch systemd")
	fmt.Println("  syswatch systemd --failed")
	fmt.Println("  syswatch systemd --limit 50")
	fmt.Println("  syswatch services --failed --watch")
	fmt.Println("  syswatch explain systemd")
}

func printDockerHelp() {
	fmt.Println("syswatch docker - running container resource usage")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  syswatch docker [options]")
	fmt.Println("  syswatch containers [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --sort cpu|memory|name    Sort containers (default: cpu)")
	fmt.Println("  --limit <number>          Number of containers to show (default: 10)")
	fmt.Println("  -w, --watch               Refresh the same docker view every 2 seconds")
	fmt.Println("  -h, --help                Show docker help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  syswatch docker")
	fmt.Println("  syswatch docker --sort memory --limit 5")
	fmt.Println("  syswatch docker --sort cpu --watch")
	fmt.Println("  syswatch containers -w")
	fmt.Println("  syswatch explain docker")
}

func printExplainHelp() {
	fmt.Println("syswatch explain - metric guide and learning notes")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  syswatch explain")
	fmt.Println("  syswatch explain <topic>")
	fmt.Println()
	fmt.Println("Topics:")
	for _, topic := range explain.Topics() {
		fmt.Println("  " + topic)
	}
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  syswatch explain")
	fmt.Println("  syswatch explain cpu")
	fmt.Println("  syswatch explain memory")
	fmt.Println("  syswatch explain load")
	fmt.Println("  syswatch explain network")
	fmt.Println("  syswatch explain docker")
	fmt.Println("  syswatch explain systemd")
}
