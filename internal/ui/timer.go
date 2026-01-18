package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type TimerModel struct {
	TotalTime      time.Duration
	StartTime      time.Time
	PauseTime      time.Time
	Title          string
	Running        bool
	Finished       bool
	PausedDuration time.Duration
}

func NewTimerModel(durationMinutes int, title string) TimerModel {
	d := time.Duration(durationMinutes) * time.Minute
	return TimerModel{
		TotalTime:      d,
		StartTime:      time.Now(),
		Title:          title,
		Running:        true,
		Finished:       false,
		PausedDuration: 0,
	}
}

func (m TimerModel) Init() tea.Cmd {
	return nil
}

type TickMsg time.Time

func Tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

func (m TimerModel) Update(msg tea.Msg) (TimerModel, tea.Cmd) {
	switch msg := msg.(type) {
	case TickMsg:
		if m.Running && !m.Finished {
			// Calculate remaining based on StartTime
			elapsed := time.Since(m.StartTime) - m.PausedDuration
			remaining := m.TotalTime - elapsed

			if remaining <= 0 {
				m.Finished = true
				m.Running = false
				return m, nil
			}
			return m, Tick()
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "p", "space":
			m.Running = !m.Running
			if !m.Running {
				// Just paused
				m.PauseTime = time.Now()
			} else {
				// Resumed: add the pause duration
				m.PausedDuration += time.Since(m.PauseTime)
				return m, Tick()
			}
		}
	}
	return m, nil
}

func (m TimerModel) View() string {
	status := "RUNNING"
	if !m.Running {
		status = "PAUSED"
	}
	if m.Finished {
		status = "DONE"
	}

	// Recalculate remaining for display
	elapsed := time.Since(m.StartTime) - m.PausedDuration
	if !m.Running {
		// If paused, don't count the time since last pause start
		elapsed = time.Since(m.StartTime) - (m.PausedDuration + time.Since(m.PauseTime))
	}

	remaining := m.TotalTime - elapsed
	if remaining < 0 {
		remaining = 0
	}

	// Simple progress bar
	percent := 0.0
	if m.TotalTime > 0 {
		percent = float64(elapsed) / float64(m.TotalTime)
	}
	if percent > 1.0 {
		percent = 1.0
	}
	if percent < 0 {
		percent = 0
	}

	width := 40
	bars := int(percent * float64(width))
	progressBar := ""
	for i := 0; i < width; i++ {
		if i < bars {
			progressBar += "█"
		} else {
			progressBar += "░"
		}
	}

	return AppStyle.Render(fmt.Sprintf(
		`%s

%s
%s
%s

Time Remaining: %s

[P/Space] Pause/Resume  [Q/Esc] Quit/List
`,
		TitleStyle.Render(m.Title),
		status,
		progressBar,
		"", // spacing
		remaining.Round(time.Second),
	))
}
