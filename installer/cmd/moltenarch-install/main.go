// moltenarch-install is the MoltenArch text-mode installer. It runs from the
// live ISO as root, copies the live system to a disk and configures it (see
// docs/installer.md). --dry-run walks the whole wizard and logs the commands
// it would run without touching anything, which also works on a workstation.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yankikucuk/moltenarch/installer/internal/install"
	"github.com/yankikucuk/moltenarch/installer/internal/system"
	"github.com/yankikucuk/moltenarch/installer/internal/ui"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "walk through the installer and log commands without running them")
	logPath := flag.String("log", "/var/log/moltenarch-install.log", "transcript of every command and its output")
	liveRoot := flag.String("live-root", install.DefaultLiveRoot, "mounted live root filesystem to copy")
	target := flag.String("target", install.DefaultTarget, "mount point used for the target system")
	flag.Parse()

	if !*dryRun && os.Geteuid() != 0 {
		fmt.Fprintln(os.Stderr, "moltenarch-install must run as root (try: sudo moltenarch-install)")
		os.Exit(1)
	}

	logFile, err := os.OpenFile(*logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		// Fall back to a temporary log (for --dry-run as a normal user).
		logFile, err = os.CreateTemp("", "moltenarch-install-*.log")
		if err != nil {
			fmt.Fprintln(os.Stderr, "cannot open a log file:", err)
			os.Exit(1)
		}
		*logPath = logFile.Name()
	}
	defer logFile.Close()

	var runner system.Runner
	if *dryRun {
		runner = &system.DryRunner{Log: logFile}
	} else {
		runner = system.CommandRunner{Log: logFile}
	}

	disks, err := system.ListDisks(system.CommandRunner{Log: logFile})
	if err != nil {
		fmt.Fprintln(logFile, "listing disks:", err)
	}
	if *dryRun && len(disks) == 0 {
		disks = []system.Disk{{Path: "/dev/dry0", SizeBytes: 64 << 30, Model: "Dry-run disk", Transport: "none"}}
	}

	wizard, err := ui.Run(ui.Options{Runner: runner, Disks: disks, LogPath: *logPath, LiveRoot: *liveRoot, Target: *target, DryRun: *dryRun})
	if err != nil {
		fmt.Fprintln(os.Stderr, "installer error:", err)
		os.Exit(1)
	}
	if failure := wizard.Failed(); failure != nil {
		fmt.Fprintf(os.Stderr, "installation failed: %v\nsee %s\n", failure, *logPath)
		os.Exit(2)
	}
	if wizard.Finished() {
		fmt.Println("MoltenArch installed. Log:", *logPath)
	}
}
