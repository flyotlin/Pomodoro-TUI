package app

import (
	"fmt"
	"os/exec"
	"pomodoro/internal/db"
	"pomodoro/internal/ui"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type activeView int

const (
	ViewList activeView = iota
	ViewForm
	ViewTimer
)

type Model struct {
	repo       *db.Repository
	activeView activeView
	width      int
	height     int

	listModel  ui.ListModel
	formModel  ui.FormModel
	timerModel ui.TimerModel

	currentSessionID int64
}

func NewModel(repo *db.Repository) Model {
	sessions, _ := repo.ListSessions(10) // Initial load

	return Model{
		repo:       repo,
		activeView: ViewList,
		listModel:  ui.NewListModel(sessions, 80, 24), // Default size, updated later
		formModel:  ui.NewFormModel(),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Global keys
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}

		switch m.activeView {
		case ViewList:
			switch msg.String() {
			case "n":
				m.activeView = ViewForm
				m.formModel = ui.NewFormModel() // Reset form
				cmds = append(cmds, m.formModel.Init())
			case "q":
				return m, tea.Quit
			}
		case ViewForm:
			switch msg.String() {
			case "esc":
				m.activeView = ViewList
			case "enter":
				// If form submitted (handled in form Update usually, but here we check focus)
				if m.formModel.Focused == len(m.formModel.Inputs)-1 {
					m.startTimer()
					m.activeView = ViewTimer
					cmds = append(cmds, ui.Tick())
				}
			}
		case ViewTimer:
			switch msg.String() {
			case "q", "esc":
				// Stop timer, maybe prompt? For now just go back to list
				m.finishTimer(db.StatusCancelled)
				m.activeView = ViewList
				m.loadHistory()
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.listModel.SetSize(msg.Width, msg.Height)

	case ui.TickMsg:
		if m.activeView == ViewTimer {
			var subCmd tea.Cmd
			m.timerModel, subCmd = m.timerModel.Update(msg)
			if m.timerModel.Finished {
				m.notify()
				m.finishTimer(db.StatusCompleted)
				m.activeView = ViewList
				m.loadHistory()
			}
			cmds = append(cmds, subCmd)
		}
	}

	// Update child models
	switch m.activeView {
	case ViewList:
		m.listModel, cmd = m.listModel.Update(msg)
		cmds = append(cmds, cmd)
	case ViewForm:
		m.formModel, cmd = m.formModel.Update(msg)
		cmds = append(cmds, cmd)
	case ViewTimer:
		m.timerModel, cmd = m.timerModel.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) startTimer() {
	title, duration, desc, labels := m.formModel.GetValues()
	m.timerModel = ui.NewTimerModel(duration, title)

	// Save to DB
	s := &db.Session{
		Title:           title,
		Description:     desc,
		Labels:          labels,
		DurationMinutes: duration,
		BreakMinutes:    5, // Default for now
		StartedAt:       time.Now(),
		Status:          db.StatusRunning,
	}
	id, err := m.repo.CreateSession(s)
	if err == nil {
		m.currentSessionID = id
	}
}

func (m *Model) finishTimer(status db.SessionStatus) {
	m.repo.UpdateSessionStatus(m.currentSessionID, status, time.Now())
}

func (m *Model) loadHistory() {
	sessions, _ := m.repo.ListSessions(50)
	m.listModel.Refresh(sessions)
}

func (m *Model) notify() {
	// Mac notification
	exec.Command("osascript", "-e", fmt.Sprintf(`display notification "Timer Finished" with title "%s" sound name "Glass"`, m.timerModel.Title)).Start()
}

func (m Model) View() string {
	switch m.activeView {
	case ViewList:
		return m.listModel.View()
	case ViewForm:
		return m.formModel.View()
	case ViewTimer:
		return m.timerModel.View()
	}
	return ""
}
