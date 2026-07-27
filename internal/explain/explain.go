package explain

import (
	"fmt"
	"sort"
	"strings"

	"github.com/pterm/pterm"
)

type Topic struct {
	Name     string
	Summary  string
	Sections []Section
}

type Section struct {
	Title string
	Lines []string
}

var topics = map[string]Topic{
	"cpu": {
		Name:    "cpu",
		Summary: "CPU usage shows how much processor time was busy doing work during a sample.",
		Sections: []Section{
			{Title: "How to read it", Lines: []string{
				"Low CPU means the machine has processor headroom.",
				"High CPU means programs are actively using processor time.",
				"A short spike is normal; sustained high CPU is what matters.",
			}},
			{Title: "Where it comes from", Lines: []string{
				"Linux exposes CPU counters through /proc/stat.",
				"syswatch reads CPU usage through gopsutil, which uses OS-specific sources.",
				"CPU percent needs a time sample because CPU counters are cumulative.",
			}},
			{Title: "Useful next command", Lines: []string{"syswatch processes --sort cpu"}},
		},
	},
	"memory": {
		Name:    "memory",
		Summary: "Memory usage shows how much RAM is currently used by apps, the OS, cache, and related memory structures.",
		Sections: []Section{
			{Title: "How to read it", Lines: []string{
				"Used memory is not always bad; modern OSes use free RAM for cache.",
				"High memory becomes interesting when the system starts slowing down or swapping.",
				"Use process view to find which programs are using the most memory.",
			}},
			{Title: "Where it comes from", Lines: []string{
				"Linux exposes memory details through /proc/meminfo.",
				"macOS exposes memory information through system APIs and vm statistics.",
				"syswatch reads normalized values through gopsutil/mem.",
			}},
			{Title: "Useful next command", Lines: []string{"syswatch processes --sort memory"}},
		},
	},
	"disk": {
		Name:    "disk",
		Summary: "Disk usage shows how much space is used on a mounted filesystem such as /.",
		Sections: []Section{
			{Title: "How to read it", Lines: []string{
				"A filesystem can become full even if other disks still have space.",
				"The mount point matters: /, /home, /var, and external disks can be separate filesystems.",
				"Disk usage is calculated from filesystem block counts, not by scanning every file.",
			}},
			{Title: "Where it comes from", Lines: []string{
				"Linux and macOS expose filesystem usage through statfs-style system calls.",
				"syswatch reads normalized disk usage through gopsutil/disk.",
			}},
			{Title: "Useful next command", Lines: []string{"syswatch status"}},
		},
	},
	"load": {
		Name:    "load",
		Summary: "Load average estimates how much work is running or waiting over 1, 5, and 15 minutes.",
		Sections: []Section{
			{Title: "How to read it", Lines: []string{
				"Compare load with the number of CPU threads.",
				"Load 2 on a 10-CPU machine is usually fine.",
				"Load 12 on a 10-CPU machine may mean work is waiting.",
				"The 1-minute value is recent pressure; 15-minute value is the longer trend.",
			}},
			{Title: "Where it comes from", Lines: []string{
				"Linux exposes load average through /proc/loadavg and uptime.",
				"syswatch reads normalized load values through gopsutil/load.",
			}},
			{Title: "Useful next command", Lines: []string{"syswatch doctor"}},
		},
	},
	"network": {
		Name:    "network",
		Summary: "Network counters show traffic received and sent through each network interface.",
		Sections: []Section{
			{Title: "How to read it", Lines: []string{
				"One-shot mode shows cumulative traffic since the interface counters started.",
				"Watch mode compares two samples to calculate download and upload speed.",
				"Errors and drops can point to network or driver issues.",
			}},
			{Title: "Where it comes from", Lines: []string{
				"Linux exposes interface counters through /proc/net/dev.",
				"macOS exposes interface counters through system network APIs.",
				"syswatch reads normalized counters through gopsutil/net.",
			}},
			{Title: "Useful next command", Lines: []string{"syswatch network --watch", "syswatch network --interface en0 --watch"}},
		},
	},
	"processes": {
		Name:    "processes",
		Summary: "Process view shows which running programs are using CPU and memory.",
		Sections: []Section{
			{Title: "How to read it", Lines: []string{
				"PID is the process ID assigned by the OS.",
				"CPU percent can exceed 100% when a process uses multiple CPU threads.",
				"Memory is shown as resident memory plus percent of total memory.",
			}},
			{Title: "Where it comes from", Lines: []string{
				"Linux exposes process details under /proc/<pid>.",
				"macOS exposes process details through system process APIs.",
				"syswatch reads normalized process information through gopsutil/process.",
			}},
			{Title: "Useful next command", Lines: []string{"syswatch processes --sort cpu", "syswatch processes --sort memory --watch"}},
		},
	},
	"systemd": {
		Name:    "systemd",
		Summary: "Systemd view shows Linux service units and whether they are active, inactive, or failed.",
		Sections: []Section{
			{Title: "How to read it", Lines: []string{
				"A service unit is a background program managed by systemd, such as ssh.service or docker.service.",
				"active means systemd considers the service running or completed successfully.",
				"failed means systemd tried to run the service and it exited with an error.",
				"inactive means the service is installed or known, but not currently running.",
			}},
			{Title: "Where it comes from", Lines: []string{
				"syswatch reads systemctl list-units --type=service.",
				"systemctl talks to the systemd manager over the system bus.",
				"Reading service state usually does not need root; restarting or changing services is different.",
			}},
			{Title: "Useful next command", Lines: []string{"syswatch systemd --failed", "syswatch systemd --watch"}},
		},
	},
	"docker": {
		Name:    "docker",
		Summary: "Docker view shows resource usage for running containers through Docker's own stats output.",
		Sections: []Section{
			{Title: "How to read it", Lines: []string{
				"CPU shows how much processor time each container is using now.",
				"Memory shows current container memory use and percent of its available limit.",
				"Net I/O and Block I/O show network and disk traffic counted by Docker.",
				"PIDs shows how many processes or threads are running inside the container.",
			}},
			{Title: "Where it comes from", Lines: []string{
				"syswatch reads docker stats --no-stream through the Docker CLI.",
				"On Linux, Docker gets these numbers from kernel features such as cgroups and namespaces.",
				"syswatch does not ask for root; your user only needs permission to talk to the Docker daemon.",
			}},
			{Title: "Useful next command", Lines: []string{"syswatch docker --watch", "syswatch docker --sort memory"}},
		},
	},
	"doctor": {
		Name:    "doctor",
		Summary: "Doctor turns raw metrics into simple health signals and next-step commands.",
		Sections: []Section{
			{Title: "How to read it", Lines: []string{
				"OK means the check is below syswatch's default warning threshold.",
				"WARNING means the value crossed a warning threshold.",
				"CRITICAL means the value crossed a critical threshold.",
				"UNKNOWN means syswatch could not evaluate the check reliably.",
			}},
			{Title: "Where the labels come from", Lines: []string{
				"The state names follow Nagios-style monitoring states.",
				"The threshold values are syswatch defaults and may become configurable later.",
			}},
			{Title: "Useful next command", Lines: []string{"syswatch doctor --watch"}},
		},
	},
}

func Print(topicName string) error {
	if topicName == "" {
		return printIndex()
	}

	topic, ok := topics[strings.ToLower(topicName)]
	if !ok {
		return fmt.Errorf("unknown explain topic %q", topicName)
	}

	header := pterm.DefaultBox.
		WithBoxStyle(pterm.NewStyle(pterm.FgCyan)).
		WithLeftPadding(2).
		WithRightPadding(2).
		Sprint("syswatch explain: " + topic.Name)

	pterm.Println(header)
	pterm.Println()
	pterm.Info.Println(topic.Summary)
	pterm.Println()

	for _, section := range topic.Sections {
		pterm.DefaultSection.Println(section.Title)
		for _, line := range section.Lines {
			pterm.DefaultBulletList.WithItems([]pterm.BulletListItem{{Text: line}}).Render()
		}
		pterm.Println()
	}

	return nil
}

func printIndex() error {
	names := Topics()
	data := pterm.TableData{{"Topic", "Summary"}}
	for _, name := range names {
		topic := topics[name]
		data = append(data, []string{topic.Name, topic.Summary})
	}

	header := pterm.DefaultBox.
		WithTitle("syswatch explain").
		WithTitleTopCenter().
		WithBoxStyle(pterm.NewStyle(pterm.FgCyan)).
		WithLeftPadding(2).
		WithRightPadding(2).
		Sprint("metric guide and Linux learning notes")

	pterm.Println(header)
	pterm.Println()
	if err := pterm.DefaultTable.WithHasHeader().WithBoxed().WithData(data).Render(); err != nil {
		return err
	}
	pterm.Println()
	pterm.Info.Println("Run `syswatch explain <topic>` for details.")
	return nil
}

func Topics() []string {
	names := make([]string, 0, len(topics))
	for name := range topics {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
