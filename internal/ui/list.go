package ui

import (
	"fmt"
	"pomodoro/internal/db"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ListModel struct {
	list list.Model
}

type item struct {
	session db.Session
}

func (i item) Title() string { return i.session.Title }
func (i item) Description() string {
	statusStr := string(i.session.Status)
	dateStr := i.session.StartedAt.Format("2006-01-02 15:04")
	return fmt.Sprintf("[%s] %d min | %s", statusStr, i.session.DurationMinutes, dateStr)
}
func (i item) FilterValue() string { return i.session.Title }

func NewListModel(sessions []db.Session, width, height int) ListModel {
	items := make([]list.Item, len(sessions))
	for i, s := range sessions {
		items[i] = item{session: s}
	}

	// Calculate list height based on available space
	// Header uses some lines, so we subtract
	l := list.New(items, list.NewDefaultDelegate(), width, height-6) // Increase margin for footer
	l.Title = "History"
	l.SetShowHelp(false)         // We will render our own simple footer
	l.SetFilteringEnabled(false) // Simplify for now

	return ListModel{list: l}
}

func (m ListModel) Init() tea.Cmd {
	return nil
}

func (m ListModel) Update(msg tea.Msg) (ListModel, tea.Cmd) {
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m ListModel) View() string {
	helpView := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("\n  [N] New Timer  [Q] Quit  [↑/↓] Navigate")
	return AppStyle.Render(m.list.View() + helpView)
}

func (m *ListModel) SetSize(width, height int) {
	m.list.SetSize(width, height-6)
}

func (m *ListModel) Refresh(sessions []db.Session) {
	items := make([]list.Item, len(sessions))
	for i, s := range sessions {
		items[i] = item{session: s}
	}
	m.list.SetItems(items)
}
