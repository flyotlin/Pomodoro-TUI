package ui

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type FormModel struct {
	Inputs  []textinput.Model
	Focused int
	Err     error
}

func NewFormModel() FormModel {
	inputs := make([]textinput.Model, 4)

	inputs[0] = textinput.New()
	inputs[0].Placeholder = "Title"
	inputs[0].Focus()
	inputs[0].CharLimit = 50
	inputs[0].Width = 30

	inputs[1] = textinput.New()
	inputs[1].Placeholder = "Duration (minutes, default 25)"
	inputs[1].CharLimit = 5
	inputs[1].Width = 10

	inputs[2] = textinput.New()
	inputs[2].Placeholder = "Description"
	inputs[2].CharLimit = 100
	inputs[2].Width = 50

	inputs[3] = textinput.New()
	inputs[3].Placeholder = "Labels (comma separated)"
	inputs[3].CharLimit = 50
	inputs[3].Width = 30

	return FormModel{
		Inputs:  inputs,
		Focused: 0,
	}
}

func (m FormModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m FormModel) Update(msg tea.Msg) (FormModel, tea.Cmd) {
	var cmds []tea.Cmd = make([]tea.Cmd, len(m.Inputs))

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "shift+tab", "enter", "up", "down":
			s := msg.String()

			if s == "enter" && m.Focused == len(m.Inputs)-1 {
				// Submit form handled by parent
				return m, nil
			}

			if s == "up" || s == "shift+tab" {
				m.Focused--
			} else {
				m.Focused++
			}

			if m.Focused > len(m.Inputs)-1 {
				if s == "enter" {
					m.Focused = len(m.Inputs) - 1
				} else {
					m.Focused = 0
				}
			} else if m.Focused < 0 {
				m.Focused = len(m.Inputs) - 1
			}

			for i := 0; i <= len(m.Inputs)-1; i++ {
				if i == m.Focused {
					cmds = append(cmds, m.Inputs[i].Focus())
					m.Inputs[i].PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
					m.Inputs[i].TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
				} else {
					m.Inputs[i].Blur()
					m.Inputs[i].PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
					m.Inputs[i].TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
				}
			}
			return m, tea.Batch(cmds...)
		}
	}

	for i := range m.Inputs {
		m.Inputs[i], cmds[i] = m.Inputs[i].Update(msg)
	}

	return m, tea.Batch(cmds...)
}

func (m FormModel) View() string {
	return AppStyle.Render(fmt.Sprintf(
		`Create New Timer

 %s
 %s
 %s
 %s

 [Enter] Next/Submit  [Esc] Cancel
`,
		m.Inputs[0].View(),
		m.Inputs[1].View(),
		m.Inputs[2].View(),
		m.Inputs[3].View(),
	))
}

func (m FormModel) GetValues() (title string, duration int, desc string, labels string) {
	title = m.Inputs[0].Value()
	if title == "" {
		title = "Pomodoro"
	}

	dStr := m.Inputs[1].Value()
	d, err := strconv.Atoi(dStr)
	if err != nil || d <= 0 {
		d = 25
	}
	duration = d

	desc = m.Inputs[2].Value()
	labels = m.Inputs[3].Value()
	return
}
