package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/yankikucuk/moltenarch/installer/internal/install"
	"github.com/yankikucuk/moltenarch/installer/internal/system"
)

func enter() tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyEnter} }
func down() tea.KeyMsg  { return tea.KeyMsg{Type: tea.KeyDown} }

func typed(text string) []tea.Msg {
	var messages []tea.Msg
	for _, r := range text {
		messages = append(messages, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return messages
}

// walk feeds messages to the wizard, as a terminal would.
func walk(w *Wizard, messages ...tea.Msg) {
	for _, message := range messages {
		w.Update(message)
	}
}

func current(w *Wizard) string { return w.steps[w.index].Title() }

func newTestWizard() *Wizard {
	disks := []system.Disk{{Path: "/dev/vda", SizeBytes: 64 << 30, Model: "Virtual disk", Partitions: []system.Partition{
		{Path: "/dev/vda1", Filesystem: "vfat", TypeName: "EFI System", SizeBytes: 512 << 20},
		{Path: "/dev/vda2", Filesystem: "ext4", TypeName: "Linux filesystem", SizeBytes: 60 << 30},
	}}}
	w := New(Options{Runner: &system.DryRunner{}, Disks: disks, DryRun: true})
	w.Init()
	return w
}

// TestWizardDefaultPath walks every screen with its default answer and
// checks the plan that reaches the summary.
func TestWizardDefaultPath(t *testing.T) {
	w := newTestWizard()
	expected := []string{"Welcome to MoltenArch", "Language", "Keyboard layout", "Timezone", "Target disk", "Disk layout",
		"Root filesystem", "Swap", "Disk encryption", "Wi-Fi (optional)", "Your account"}
	for _, title := range expected {
		if got := current(w); got != title {
			t.Fatalf("expected screen %q, on %q", title, got)
		}
		if title == "Timezone" {
			walk(w, typed("Istanbul")...)
		}
		if title == "Your account" {
			walk(w, typed("wonder")...)
			walk(w, tea.KeyMsg{Type: tea.KeyTab})
			walk(w, typed("yanki")...)
			walk(w, tea.KeyMsg{Type: tea.KeyTab})
			walk(w, typed("secret1")...)
			walk(w, tea.KeyMsg{Type: tea.KeyTab})
			walk(w, typed("secret1")...)
			walk(w, tea.KeyMsg{Type: tea.KeyTab})
		}
		walk(w, enter())
	}
	if got := current(w); got != "Summary" {
		t.Fatalf("expected the summary, on %q", got)
	}
	plan := w.Plan()
	if plan.Disk.Path != "/dev/vda" || plan.DiskMode != install.EraseDisk || plan.Filesystem != install.Ext4 {
		t.Errorf("disk choices wrong: %+v", plan)
	}
	if plan.Swap != install.SwapZram || plan.Encrypt || plan.Snapshots != true {
		t.Errorf("defaults wrong: swap %q encrypt %v snapshots %v", plan.Swap, plan.Encrypt, plan.Snapshots)
	}
	if plan.Hostname != "wonder" || plan.Username != "yanki" || plan.Timezone != "Europe/Istanbul" {
		t.Errorf("account or timezone wrong: %+v", plan)
	}
	if err := plan.Validate(); err != nil {
		t.Errorf("the plan does not validate: %v", err)
	}
}

// TestWizardBtrfsShowsSnapshots: the snapshots screen appears for btrfs
// only, and the swap list offers a file only on ext4.
func TestWizardBtrfsShowsSnapshots(t *testing.T) {
	w := newTestWizard()
	for current(w) != "Root filesystem" {
		if current(w) == "Timezone" {
			walk(w, typed("Istanbul")...)
		}
		walk(w, enter())
	}
	walk(w, down(), enter()) // btrfs
	if got := current(w); got != "Swap" {
		t.Fatalf("expected Swap after the filesystem, on %q", got)
	}
	choices := w.steps[w.index].(*choiceStep).visible()
	for _, c := range choices {
		if c.Value == string(install.SwapFile) {
			t.Error("a swap file is offered on btrfs")
		}
	}
	walk(w, enter())
	if got := current(w); got != "Snapshots" {
		t.Fatalf("expected Snapshots for btrfs, on %q", got)
	}
	walk(w, down(), enter()) // no snapshots
	if w.Plan().Snapshots {
		t.Error("snapshots still on after choosing no")
	}
	if got := current(w); got != "Disk encryption" {
		t.Fatalf("expected Disk encryption, on %q", got)
	}
}

// TestWizardReuseAsksPartitions: the partition pickers appear only when
// existing partitions are reused, and they list the disk's partitions.
func TestWizardReuseAsksPartitions(t *testing.T) {
	w := newTestWizard()
	for current(w) != "Disk layout" {
		if current(w) == "Timezone" {
			walk(w, typed("Istanbul")...)
		}
		walk(w, enter())
	}
	walk(w, down(), enter()) // use existing partitions
	if got := current(w); got != "Root partition" {
		t.Fatalf("expected Root partition, on %q", got)
	}
	walk(w, down(), enter()) // /dev/vda2
	if got := current(w); got != "EFI system partition" {
		t.Fatalf("expected EFI system partition, on %q", got)
	}
	walk(w, enter())
	plan := w.Plan()
	if plan.RootPartition.Path != "/dev/vda2" || plan.ESPPartition.Path != "/dev/vda1" {
		t.Errorf("partitions wrong: root %q esp %q", plan.RootPartition.Path, plan.ESPPartition.Path)
	}
}
