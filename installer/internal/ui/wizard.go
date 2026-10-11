package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/yankikucuk/moltenarch/installer/internal/install"
	"github.com/yankikucuk/moltenarch/installer/internal/system"
)

// Options configure the wizard.
type Options struct {
	Runner   system.Runner
	Disks    []system.Disk
	LogPath  string
	LiveRoot string
	Target   string
	DryRun   bool
}

// Wizard is the top-level bubbletea model.
type Wizard struct {
	options Options
	plan    install.Plan
	steps   []step
	index   int
	width   int
	height  int

	wifiNetworks []system.WifiNetwork

	// installation state
	progress    progress.Model
	current     install.Progress
	recentLines []string
	installing  bool
	finished    bool
	failure     error
	events      chan install.Progress
}

// New builds the wizard with every step wired to the plan.
func New(options Options) *Wizard {
	w := &Wizard{options: options, progress: progress.New(progress.WithGradient("#f5b8c8", "#f9d5de"))}
	w.plan.Filesystem = install.Ext4
	w.plan.Swap = install.SwapZram
	w.plan.Snapshots = true
	w.plan.DiskMode = install.EraseDisk
	w.plan.Locale = "en_US.UTF-8"
	w.plan.Keymap = "us"
	w.plan.Timezone = "UTC"
	w.plan.Hostname = "moltenarch"
	w.steps = w.buildSteps()
	return w
}

func (w *Wizard) buildSteps() []step {
	var steps []step

	steps = append(steps, &textStep{
		title: "Welcome to MoltenArch",
		hint:  "Enter to begin · Ctrl+C to quit",
		lines: []string{
			"Make some wonders.",
			"",
			"This installer copies the live system to a disk of your choice and",
			"turns it into a permanent MoltenArch installation with the i3 desktop.",
			"",
			"You will choose: language and keyboard, timezone, the target disk,",
			"filesystem and encryption, then your user account.",
			"",
			warningStyle.Render("The chosen disk is erased completely."),
		},
	})

	localeChoices := make([]choice, 0)
	for _, l := range system.Locales() {
		localeChoices = append(localeChoices, choice{Label: fmt.Sprintf("%-14s %s", l.Code, l.Name), Value: l.Code})
	}
	steps = append(steps, newChoiceStep("Language", "↑↓ move · Enter select · Esc back", localeChoices, func(v string) { w.plan.Locale = v }))

	keymapChoices := make([]choice, 0)
	for _, k := range system.Keymaps() {
		keymapChoices = append(keymapChoices, choice{Label: fmt.Sprintf("%-10s %s", k.Code, k.Name), Value: k.Code})
	}
	steps = append(steps, newChoiceStep("Keyboard layout", "↑↓ move · Enter select · Esc back", keymapChoices, func(v string) { w.plan.Keymap = v }))

	zoneChoices := make([]choice, 0)
	for _, zone := range system.Timezones() {
		zoneChoices = append(zoneChoices, choice{Label: zone, Value: zone})
	}
	timezone := newChoiceStep("Timezone", "type to filter · ↑↓ move · Enter select · Esc back", zoneChoices, func(v string) { w.plan.Timezone = v })
	timezone.filterable = true
	steps = append(steps, timezone)

	diskChoices := make([]choice, 0)
	for _, d := range w.options.Disks {
		diskChoices = append(diskChoices, choice{Label: d.Label(), Value: d.Path})
	}
	if len(diskChoices) == 0 {
		diskChoices = append(diskChoices, choice{Label: "no usable disk found (attach a disk and restart the installer)", Value: ""})
	}
	steps = append(steps, newChoiceStep("Target disk", "the selected disk will be erased · Esc back", diskChoices, func(v string) {
		for _, d := range w.options.Disks {
			if d.Path == v {
				w.plan.Disk = d
			}
		}
		// What else lives on this disk, for the summary. The dry run of
		// the tests has no real partitions, so the probe mounts nothing.
		w.plan.OtherSystems = system.OtherSystems(w.options.Runner, w.plan.Disk)
	}))

	steps = append(steps, newChoiceStep("Disk layout", "↑↓ move · Enter select · Esc back", []choice{
		{Label: "Erase the whole disk — fresh GPT, EFI partition and root (recommended)", Value: string(install.EraseDisk)},
		{Label: "Use existing partitions — format one as root, keep an existing EFI partition", Value: string(install.UsePartitions)},
	}, func(v string) { w.plan.DiskMode = install.DiskMode(v) }))

	rootPick := newChoiceStep("Root partition", "this partition will be formatted · Esc back", nil, func(v string) {
		for _, part := range w.plan.Disk.Partitions {
			if part.Path == v {
				w.plan.RootPartition = part
			}
		}
	})
	rootPick.choicesFunc = func() []choice {
		var choices []choice
		for _, part := range w.plan.Disk.Partitions {
			choices = append(choices, choice{Label: part.Label(), Value: part.Path})
		}
		if len(choices) == 0 {
			choices = append(choices, choice{Label: "no partitions on this disk (go back and erase the disk instead)", Value: ""})
		}
		return choices
	}
	rootPick.skip = func() bool { return w.plan.DiskMode != install.UsePartitions }
	steps = append(steps, rootPick)

	espPick := newChoiceStep("EFI system partition", "kept as it is, a MoltenArch boot entry is added · Esc back", nil, func(v string) {
		for _, part := range w.plan.Disk.Partitions {
			if part.Path == v {
				w.plan.ESPPartition = part
			}
		}
	})
	espPick.choicesFunc = func() []choice {
		var choices []choice
		for _, part := range w.plan.Disk.Partitions {
			if part.IsEFISystem() && part.Path != w.plan.RootPartition.Path {
				choices = append(choices, choice{Label: part.Label(), Value: part.Path})
			}
		}
		if len(choices) == 0 {
			choices = append(choices, choice{Label: "no EFI system partition found (go back and erase the disk instead)", Value: ""})
		}
		return choices
	}
	espPick.skip = func() bool { return w.plan.DiskMode != install.UsePartitions }
	steps = append(steps, espPick)

	steps = append(steps, newChoiceStep("Root filesystem", "↑↓ move · Enter select · Esc back", []choice{
		{Label: "ext4   — simple and robust (recommended)", Value: string(install.Ext4)},
		{Label: "btrfs  — snapshots and compression, @ and @home subvolumes", Value: string(install.Btrfs)},
	}, func(v string) { w.plan.Filesystem = install.Filesystem(v) }))

	swapPick := newChoiceStep("Swap", "↑↓ move · Enter select · Esc back", nil, func(v string) { w.plan.Swap = install.SwapMode(v) })
	swapPick.choicesFunc = func() []choice {
		choices := []choice{{Label: "zram   — compressed swap in memory, half the RAM up to 4 GiB (recommended)", Value: string(install.SwapZram)}}
		if w.plan.Filesystem == install.Ext4 {
			choices = append(choices, choice{Label: "file   — a 4 GiB /swapfile on the root filesystem", Value: string(install.SwapFile)})
		}
		return append(choices, choice{Label: "none   — no swap", Value: string(install.SwapNone)})
	}
	steps = append(steps, swapPick)

	snapshotPick := newChoiceStep("Snapshots", "btrfs only · ↑↓ move · Enter select · Esc back", []choice{
		{Label: "Yes    — @snapshots subvolume, one snapshot before every pacman transaction (recommended)", Value: "yes"},
		{Label: "No", Value: "no"},
	}, func(v string) { w.plan.Snapshots = v == "yes" })
	snapshotPick.skip = func() bool { return w.plan.Filesystem != install.Btrfs }
	steps = append(steps, snapshotPick)

	steps = append(steps, newChoiceStep("Disk encryption", "↑↓ move · Enter select · Esc back", []choice{
		{Label: "No encryption", Value: "no"},
		{Label: "LUKS2 full-disk encryption (passphrase asked at boot)", Value: "yes"},
	}, func(v string) { w.plan.Encrypt = v == "yes" }))

	passphrase := newFormStep("Encryption passphrase", "Tab next field · Enter continue · Esc back",
		[]*field{newField("Passphrase", "at least 8 characters", true), newField("Repeat", "", true)},
		func(values []string) error {
			if len(values[0]) < 8 {
				return fmt.Errorf("the passphrase needs at least 8 characters")
			}
			if values[0] != values[1] {
				return fmt.Errorf("the passphrases differ")
			}
			return nil
		},
		func(values []string) { w.plan.Passphrase = values[0] })
	passphrase.skip = func() bool { return !w.plan.Encrypt }
	steps = append(steps, passphrase)

	wifiPick := newChoiceStep("Wi-Fi (optional)", "the connection is saved into the installed system · Esc back", nil, func(v string) {
		w.plan.WifiNetwork = system.WifiNetwork{}
		for _, network := range w.wifiNetworks {
			if network.SSID == v {
				w.plan.WifiNetwork = network
			}
		}
	})
	wifiPick.choicesFunc = func() []choice {
		choices := []choice{{Label: "Skip — Ethernet or no network for now", Value: ""}}
		networks, err := system.ScanWifi(w.options.Runner)
		if err == nil {
			w.wifiNetworks = networks
			for _, network := range networks {
				choices = append(choices, choice{Label: network.Label(), Value: network.SSID})
			}
		}
		return choices
	}
	steps = append(steps, wifiPick)

	wifiPassword := newFormStep("Wi-Fi password", "Enter continue · Esc back",
		[]*field{newField("Password", "", true)},
		func(values []string) error {
			if len(values[0]) < 8 {
				return fmt.Errorf("Wi-Fi passwords have at least 8 characters")
			}
			return nil
		},
		func(values []string) { w.plan.WifiPassword = values[0] })
	wifiPassword.skip = func() bool { return w.plan.WifiNetwork.SSID == "" || w.plan.WifiNetwork.Security == "" }
	steps = append(steps, wifiPassword)

	steps = append(steps, newFormStep("Your account", "Tab next field · Enter continue · Esc back",
		[]*field{
			newField("Hostname", "moltenarch", false),
			newField("Username", "lowercase, no spaces", false),
			newField("Password", "", true),
			newField("Repeat password", "", true),
			newField("Root password", "leave empty to lock root", true),
		},
		func(values []string) error {
			if values[2] != values[3] {
				return fmt.Errorf("the passwords differ")
			}
			trial := w.plan
			trial.Hostname, trial.Username, trial.UserPassword = values[0], values[1], values[2]
			if trial.Disk.Path == "" {
				trial.Disk = system.Disk{Path: "/dev/none", SizeBytes: 64 << 30}
			}
			trial.DiskMode = install.EraseDisk
			return trial.Validate()
		},
		func(values []string) {
			w.plan.Hostname, w.plan.Username, w.plan.UserPassword, w.plan.RootPassword = values[0], values[1], values[2], values[4]
		}))

	steps = append(steps, &summaryStep{wizard: w})
	steps = append(steps, &progressStep{wizard: w})
	return steps
}

// Init implements tea.Model.
func (w *Wizard) Init() tea.Cmd {
	return w.steps[0].Init()
}

func (w *Wizard) move(delta int) tea.Cmd {
	for {
		w.index += delta
		if w.index < 0 {
			w.index = 0
		}
		if w.index >= len(w.steps) {
			w.index = len(w.steps) - 1
		}
		if skipper, ok := w.steps[w.index].(interface{ shouldSkip() bool }); ok && skipper.shouldSkip() {
			if w.index == 0 || w.index == len(w.steps)-1 {
				break
			}
			continue
		}
		break
	}
	return w.steps[w.index].Init()
}

func (s *choiceStep) shouldSkip() bool { return s.skip != nil && s.skip() }
func (s *formStep) shouldSkip() bool   { return s.skip != nil && s.skip() }

// Update implements tea.Model.
func (w *Wizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := msg.(type) {
	case tea.WindowSizeMsg:
		w.width, w.height = typed.Width, typed.Height
		w.progress.Width = max(20, min(60, typed.Width-10))
		return w, nil
	case tea.KeyMsg:
		if typed.String() == "ctrl+c" && !w.installing {
			return w, tea.Quit
		}
	case install.Progress:
		w.current = typed
		if typed.Message != "" {
			w.recentLines = append(w.recentLines, typed.Message)
			if len(w.recentLines) > 6 {
				w.recentLines = w.recentLines[1:]
			}
		}
		if typed.Err != nil {
			w.installing, w.finished, w.failure = false, true, typed.Err
			return w, nil
		}
		if typed.Done {
			w.installing, w.finished = false, true
			return w, nil
		}
		return w, tea.Batch(w.progress.SetPercent(typed.Percent), w.waitForEvent())
	case progress.FrameMsg:
		model, cmd := w.progress.Update(typed)
		w.progress = model.(progress.Model)
		return w, cmd
	}

	cmd, result := w.steps[w.index].Update(msg)
	switch result {
	case next:
		if w.index == len(w.steps)-1 {
			return w, tea.Quit
		}
		return w, tea.Batch(cmd, w.move(1))
	case back:
		if w.index == 0 {
			return w, cmd
		}
		return w, tea.Batch(cmd, w.move(-1))
	case quit:
		return w, tea.Quit
	}
	return w, cmd
}

// View implements tea.Model.
func (w *Wizard) View() string {
	current := w.steps[w.index]
	header := titleStyle.Render("MoltenArch installer") + subtitleStyle.Render(fmt.Sprintf("   step %d of %d", w.index+1, len(w.steps)))
	if w.options.DryRun {
		header += warningStyle.Render("   DRY RUN: nothing is written")
	}
	body := titleStyle.Render(current.Title()) + "\n\n" + current.View()
	footer := footerStyle.Render(current.Hint())
	return frameStyle.Render(header + "\n\n" + body + "\n" + footer)
}

// Plan returns the plan as filled in so far (for logging after the run).
func (w *Wizard) Plan() install.Plan { return w.plan }

// Failed reports whether the installation ended with an error.
func (w *Wizard) Failed() error { return w.failure }

// Finished reports whether the installation ran to completion.
func (w *Wizard) Finished() bool { return w.finished && w.failure == nil }

func (w *Wizard) waitForEvent() tea.Cmd {
	return func() tea.Msg {
		event, ok := <-w.events
		if !ok {
			return nil
		}
		return event
	}
}

func (w *Wizard) startInstallation() tea.Cmd {
	w.installing = true
	w.events = make(chan install.Progress, 64)
	installer := &install.Installer{
		Plan:     w.plan,
		Runner:   w.options.Runner,
		LiveRoot: w.options.LiveRoot,
		Target:   w.options.Target,
		LogPath:  w.options.LogPath,
		Report:   func(p install.Progress) { w.events <- p },
	}
	go func() {
		defer close(w.events)
		_ = installer.Run()
	}()
	return w.waitForEvent()
}

// summaryStep shows the plan and asks for explicit confirmation.
type summaryStep struct {
	wizard  *Wizard
	confirm textinput.Model
}

func (s *summaryStep) Title() string { return "Summary" }
func (s *summaryStep) Hint() string  { return "type  install  and press Enter to start · Esc back" }

func (s *summaryStep) Init() tea.Cmd {
	s.confirm = textinput.New()
	s.confirm.Prompt = "  > "
	s.confirm.Placeholder = "install"
	s.confirm.CharLimit = 16
	return s.confirm.Focus()
}

func (s *summaryStep) Update(msg tea.Msg) (tea.Cmd, action) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc":
			return nil, back
		case "enter":
			if strings.TrimSpace(s.confirm.Value()) == "install" {
				return nil, next
			}
			return nil, stay
		}
	}
	var cmd tea.Cmd
	s.confirm, cmd = s.confirm.Update(msg)
	return cmd, stay
}

func (s *summaryStep) View() string {
	var b strings.Builder
	for _, line := range s.wizard.plan.Summary() {
		b.WriteString("  " + line + "\n")
	}
	if err := s.wizard.plan.Validate(); err != nil {
		b.WriteString("\n  " + errorStyle.Render("Cannot install: "+err.Error()) + "\n")
	}
	b.WriteString("\n" + s.confirm.View() + "\n")
	return b.String()
}

// progressStep runs the installation and shows its progress.
type progressStep struct {
	wizard *Wizard
}

func (s *progressStep) Title() string { return "Installing" }

func (s *progressStep) Hint() string {
	switch {
	case s.wizard.failure != nil:
		return "installation failed · Enter to quit"
	case s.wizard.finished:
		return "installation complete · r to reboot · Enter to quit"
	default:
		return "please wait"
	}
}

func (s *progressStep) Init() tea.Cmd {
	if s.wizard.installing || s.wizard.finished {
		return nil
	}
	return s.wizard.startInstallation()
}

func (s *progressStep) Update(msg tea.Msg) (tea.Cmd, action) {
	key, ok := msg.(tea.KeyMsg)
	if !ok || !s.wizard.finished {
		return nil, stay
	}
	switch key.String() {
	case "enter", "q":
		return nil, next
	case "r":
		if s.wizard.failure == nil {
			_, _ = s.wizard.options.Runner.Run("systemctl", "reboot")
			return nil, next
		}
	}
	return nil, stay
}

func (s *progressStep) View() string {
	var b strings.Builder
	b.WriteString("  " + s.wizard.progress.View() + "\n\n")
	b.WriteString("  " + selectedStyle.Render(s.wizard.current.Step) + "\n")
	for _, line := range s.wizard.recentLines {
		b.WriteString("  " + subtitleStyle.Render(truncate(line, 80)) + "\n")
	}
	if s.wizard.failure != nil {
		b.WriteString("\n  " + errorStyle.Render(s.wizard.failure.Error()) + "\n")
		b.WriteString("  " + subtitleStyle.Render("details: "+s.wizard.options.LogPath) + "\n")
	} else if s.wizard.finished {
		b.WriteString("\n  " + successStyle.Render("MoltenArch is installed. Remove the installation medium and reboot.") + "\n")
	}
	return b.String()
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit-1] + "…"
}

// Run starts the program on the terminal and returns when it exits.
func Run(options Options) (*Wizard, error) {
	wizard := New(options)
	program := tea.NewProgram(wizard, tea.WithAltScreen(), tea.WithOutput(os.Stdout))
	_, err := program.Run()
	return wizard, err
}
