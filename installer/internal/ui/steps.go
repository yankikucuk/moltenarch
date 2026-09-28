package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// action tells the wizard what to do after a step handled a message.
type action int

const (
	stay action = iota
	next
	back
	quit
)

// step is one screen of the wizard.
type step interface {
	Title() string
	Hint() string
	Init() tea.Cmd
	Update(tea.Msg) (tea.Cmd, action)
	View() string
}

// choice is one selectable entry of a choiceStep.
type choice struct {
	Label string
	Value string
}

// choiceStep shows a list and stores the selected value through onSelect.
// With filterable set, typing narrows the list (used for timezones).
type choiceStep struct {
	title   string
	hint    string
	choices []choice
	// choicesFunc, when set, rebuilds the list every time the step is shown
	// (partitions of the chosen disk, Wi-Fi networks in range).
	choicesFunc func() []choice
	filterable  bool
	filter      textinput.Model
	cursor      int
	onSelect    func(value string)
	// skip returns true when the step does not apply (e.g. passphrase
	// without encryption); the wizard then jumps over it.
	skip func() bool
}

func newChoiceStep(title, hint string, choices []choice, onSelect func(string)) *choiceStep {
	return &choiceStep{title: title, hint: hint, choices: choices, onSelect: onSelect}
}

func (s *choiceStep) Title() string { return s.title }
func (s *choiceStep) Hint() string  { return s.hint }

func (s *choiceStep) Init() tea.Cmd {
	if s.choicesFunc != nil {
		s.choices = s.choicesFunc()
		s.cursor = 0
	}
	if s.filterable {
		s.filter = textinput.New()
		s.filter.Placeholder = "type to filter"
		s.filter.Prompt = "  / "
		return s.filter.Focus()
	}
	return nil
}

func (s *choiceStep) visible() []choice {
	if !s.filterable || s.filter.Value() == "" {
		return s.choices
	}
	needle := strings.ToLower(s.filter.Value())
	var matches []choice
	for _, c := range s.choices {
		if strings.Contains(strings.ToLower(c.Label), needle) {
			matches = append(matches, c)
		}
	}
	return matches
}

func (s *choiceStep) Update(msg tea.Msg) (tea.Cmd, action) {
	visible := s.visible()
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "up", "ctrl+p":
			if s.cursor > 0 {
				s.cursor--
			}
			return nil, stay
		case "down", "ctrl+n":
			if s.cursor < len(visible)-1 {
				s.cursor++
			}
			return nil, stay
		case "pgup":
			s.cursor = max(0, s.cursor-10)
			return nil, stay
		case "pgdown":
			s.cursor = min(len(visible)-1, s.cursor+10)
			return nil, stay
		case "enter":
			if len(visible) == 0 {
				return nil, stay
			}
			s.onSelect(visible[s.cursor].Value)
			return nil, next
		case "esc":
			return nil, back
		}
		// Vim keys only when the list is not a text filter.
		if !s.filterable {
			switch key.String() {
			case "k":
				if s.cursor > 0 {
					s.cursor--
				}
			case "j":
				if s.cursor < len(visible)-1 {
					s.cursor++
				}
			}
			return nil, stay
		}
	}
	if s.filterable {
		var cmd tea.Cmd
		s.filter, cmd = s.filter.Update(msg)
		if s.cursor >= len(s.visible()) {
			s.cursor = 0
		}
		return cmd, stay
	}
	return nil, stay
}

func (s *choiceStep) View() string {
	var b strings.Builder
	if s.filterable {
		b.WriteString(s.filter.View() + "\n\n")
	}
	visible := s.visible()
	// Keep the cursor inside a window of 14 rows.
	const window = 14
	start := 0
	if s.cursor >= window {
		start = s.cursor - window + 1
	}
	end := min(len(visible), start+window)
	for index := start; index < end; index++ {
		if index == s.cursor {
			b.WriteString(cursorStyle.Render("  ▸ ") + selectedStyle.Render(visible[index].Label) + "\n")
		} else {
			b.WriteString("    " + visible[index].Label + "\n")
		}
	}
	if len(visible) == 0 {
		b.WriteString(subtitleStyle.Render("  nothing matches") + "\n")
	}
	if len(visible) > window {
		b.WriteString(subtitleStyle.Render(fmt.Sprintf("\n  %d of %d", s.cursor+1, len(visible))) + "\n")
	}
	return b.String()
}

// field is one input of a formStep.
type field struct {
	Label  string
	Input  textinput.Model
	Secret bool
}

// formStep collects several text values, validates them and stores them
// through onSubmit.
type formStep struct {
	title    string
	hint     string
	fields   []*field
	focus    int
	problem  string
	validate func(values []string) error
	onSubmit func(values []string)
	skip     func() bool
}

func newFormStep(title, hint string, fields []*field, validate func([]string) error, onSubmit func([]string)) *formStep {
	return &formStep{title: title, hint: hint, fields: fields, validate: validate, onSubmit: onSubmit}
}

func newField(label, placeholder string, secret bool) *field {
	input := textinput.New()
	input.Placeholder = placeholder
	input.Prompt = ""
	input.CharLimit = 64
	if secret {
		input.EchoMode = textinput.EchoPassword
		input.EchoCharacter = '•'
	}
	return &field{Label: label, Input: input, Secret: secret}
}

func (s *formStep) Title() string { return s.title }
func (s *formStep) Hint() string  { return s.hint }

func (s *formStep) Init() tea.Cmd {
	for index, f := range s.fields {
		if index == 0 {
			f.Input.Focus()
		} else {
			f.Input.Blur()
		}
	}
	return textinput.Blink
}

func (s *formStep) values() []string {
	values := make([]string, len(s.fields))
	for index, f := range s.fields {
		values[index] = f.Input.Value()
	}
	return values
}

func (s *formStep) moveFocus(delta int) tea.Cmd {
	s.fields[s.focus].Input.Blur()
	s.focus = (s.focus + delta + len(s.fields)) % len(s.fields)
	return s.fields[s.focus].Input.Focus()
}

func (s *formStep) Update(msg tea.Msg) (tea.Cmd, action) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "tab", "down":
			return s.moveFocus(1), stay
		case "shift+tab", "up":
			return s.moveFocus(-1), stay
		case "esc":
			return nil, back
		case "enter":
			if s.focus < len(s.fields)-1 {
				return s.moveFocus(1), stay
			}
			if err := s.validate(s.values()); err != nil {
				s.problem = err.Error()
				return nil, stay
			}
			s.problem = ""
			s.onSubmit(s.values())
			return nil, next
		}
	}
	var cmd tea.Cmd
	s.fields[s.focus].Input, cmd = s.fields[s.focus].Input.Update(msg)
	return cmd, stay
}

func (s *formStep) View() string {
	var b strings.Builder
	for _, f := range s.fields {
		b.WriteString("  " + labelStyle.Render(f.Label) + f.Input.View() + "\n")
	}
	if s.problem != "" {
		b.WriteString("\n  " + errorStyle.Render(s.problem) + "\n")
	}
	return b.String()
}

// textStep shows static lines and continues on Enter (welcome screen).
type textStep struct {
	title string
	hint  string
	lines []string
}

func (s *textStep) Title() string { return s.title }
func (s *textStep) Hint() string  { return s.hint }
func (s *textStep) Init() tea.Cmd { return nil }

func (s *textStep) Update(msg tea.Msg) (tea.Cmd, action) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "enter":
			return nil, next
		case "esc":
			return nil, back
		}
	}
	return nil, stay
}

func (s *textStep) View() string {
	return "  " + strings.Join(s.lines, "\n  ") + "\n"
}
