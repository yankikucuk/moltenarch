// Package ui is the bubbletea front end of the installer: a sequence of
// full-screen steps that fill an install.Plan, then a progress screen that
// runs it. Each step type lives in its own file.
package ui

import "github.com/charmbracelet/lipgloss"

// Colours follow the MoltenArch identity: dark base, white text, one pastel
// accent. ANSI-256 values keep them readable on the live console too.
var (
	accent    = lipgloss.Color("218") // pastel rose
	accentAlt = lipgloss.Color("224")
	dim       = lipgloss.Color("245")
	urgent    = lipgloss.Color("210")
	success   = lipgloss.Color("158")

	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(accent)
	subtitleStyle = lipgloss.NewStyle().Foreground(dim)
	cursorStyle   = lipgloss.NewStyle().Foreground(accent).Bold(true)
	selectedStyle = lipgloss.NewStyle().Foreground(accentAlt).Bold(true)
	labelStyle    = lipgloss.NewStyle().Foreground(dim).Width(22)
	errorStyle    = lipgloss.NewStyle().Foreground(urgent)
	successStyle  = lipgloss.NewStyle().Foreground(success)
	warningStyle  = lipgloss.NewStyle().Foreground(urgent).Bold(true)
	footerStyle   = lipgloss.NewStyle().Foreground(dim)
	frameStyle    = lipgloss.NewStyle().Padding(1, 3)
)
