// Package system wraps the external commands the installer relies on
// (lsblk, sgdisk, mkfs, cryptsetup, rsync, arch-chroot). Everything that
// touches the machine goes through a Runner so the installation logic can be
// exercised without root and without disks.
package system

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

// Runner executes commands. Implementations log every invocation.
type Runner interface {
	// Run executes a command and returns its combined output. A non-zero
	// exit status is returned as an error that includes the output.
	Run(name string, args ...string) (string, error)
	// RunInput is Run with data supplied on standard input (passphrases,
	// password lists), which therefore never appear on a command line.
	RunInput(input string, name string, args ...string) (string, error)
	// Stream runs a long command and forwards each output line to onLine,
	// for progress display.
	Stream(onLine func(string), name string, args ...string) error
}

// CommandRunner runs real commands and writes a transcript to Log.
type CommandRunner struct {
	Log io.Writer
}

func (r CommandRunner) logf(format string, args ...any) {
	if r.Log != nil {
		fmt.Fprintf(r.Log, "%s "+format+"\n", append([]any{time.Now().Format("15:04:05")}, args...)...)
	}
}

// Run implements Runner.
func (r CommandRunner) Run(name string, args ...string) (string, error) {
	return r.RunInput("", name, args...)
}

// RunInput implements Runner.
func (r CommandRunner) RunInput(input string, name string, args ...string) (string, error) {
	r.logf("$ %s %s", name, strings.Join(args, " "))
	command := exec.Command(name, args...)
	if input != "" {
		command.Stdin = strings.NewReader(input)
	}
	var output bytes.Buffer
	command.Stdout = &output
	command.Stderr = &output
	err := command.Run()
	if r.Log != nil && output.Len() > 0 {
		r.Log.Write(output.Bytes())
		if !bytes.HasSuffix(output.Bytes(), []byte("\n")) {
			io.WriteString(r.Log, "\n")
		}
	}
	if err != nil {
		return output.String(), fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, strings.TrimSpace(output.String()))
	}
	return output.String(), nil
}

// Stream implements Runner.
func (r CommandRunner) Stream(onLine func(string), name string, args ...string) error {
	r.logf("$ %s %s", name, strings.Join(args, " "))
	command := exec.Command(name, args...)
	pipe, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	command.Stderr = command.Stdout
	if err := command.Start(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	// rsync progress uses carriage returns; treat both \r and \n as line ends.
	buffer := make([]byte, 4096)
	var current strings.Builder
	for {
		count, readErr := pipe.Read(buffer)
		for _, b := range buffer[:count] {
			if b == '\n' || b == '\r' {
				if current.Len() > 0 {
					line := current.String()
					if r.Log != nil {
						fmt.Fprintln(r.Log, line)
					}
					onLine(line)
					current.Reset()
				}
				continue
			}
			current.WriteByte(b)
		}
		if readErr != nil {
			break
		}
	}
	if err := command.Wait(); err != nil {
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

// DryRunner records commands instead of executing them. It is used by
// --dry-run and by tests; Outputs lets a test supply canned command output.
type DryRunner struct {
	Log      io.Writer
	Commands []string
	Outputs  map[string]string
}

func (r *DryRunner) record(name string, args []string) string {
	line := name + " " + strings.Join(args, " ")
	r.Commands = append(r.Commands, line)
	if r.Log != nil {
		fmt.Fprintf(r.Log, "dry-run: %s\n", line)
	}
	return r.Outputs[name]
}

// Run implements Runner.
func (r *DryRunner) Run(name string, args ...string) (string, error) {
	return r.record(name, args), nil
}

// RunInput implements Runner.
func (r *DryRunner) RunInput(_ string, name string, args ...string) (string, error) {
	return r.record(name, args), nil
}

// Stream implements Runner.
func (r *DryRunner) Stream(onLine func(string), name string, args ...string) error {
	onLine(r.record(name, args))
	return nil
}
