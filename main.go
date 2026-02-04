package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	trackWidth  = 40
	trackHeight = 20
	carWidth    = 5
)

// Styles
var (
	carStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6600")).Bold(true)
	roadStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#444444"))
	guardrailStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))
	tofuGoodStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00"))
	tofuBadStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000"))
	titleStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFF00")).Bold(true)
	euroStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF00FF")).Bold(true)
)

type model struct {
	carX         int     // Car position (0 to trackWidth - carWidth)
	tofu         float64 // Tofu integrity (0-100)
	speed        float64 // Current speed
	distance     float64 // Distance traveled
	trackOffset  int     // For scrolling effect
	curves       []int   // Track curve values (-2 to +2)
	drifting     bool
	gameOver     bool
	score        int
	eurobeat     int // Eurobeat intensity (0-3)
	lastUpdate   time.Time
}

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Millisecond*50, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func initialModel() model {
	curves := make([]int, trackHeight+10)
	for i := range curves {
		curves[i] = rand.Intn(5) - 2 // -2 to +2
	}
	
	return model{
		carX:       trackWidth / 2,
		tofu:       100,
		speed:      1.0,
		distance:   0,
		curves:     curves,
		lastUpdate: time.Now(),
	}
}

func (m model) Init() tea.Cmd {
	return tick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.gameOver {
			switch msg.String() {
			case "r":
				return initialModel(), tick()
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}

		switch msg.String() {
		case "left", "a":
			m.carX -= 2
			if m.carX < 0 {
				m.carX = 0
			}
		case "right", "d":
			m.carX += 2
			if m.carX > trackWidth-carWidth {
				m.carX = trackWidth - carWidth
			}
		case "up", "w":
			m.speed += 0.2
			if m.speed > 3.0 {
				m.speed = 3.0
			}
		case "down", "s":
			m.speed -= 0.2
			if m.speed < 0.5 {
				m.speed = 0.5
			}
		case " ":
			m.drifting = !m.drifting
		case "q", "ctrl+c":
			return m, tea.Quit
		}

	case tickMsg:
		if m.gameOver {
			return m, tick()
		}

		// Update game state
		m.distance += m.speed
		m.trackOffset++

		// Generate new curve section
		if m.trackOffset%3 == 0 {
			newCurve := rand.Intn(5) - 2
			m.curves = append(m.curves[1:], newCurve)
		}

		// Calculate track center based on curves
		trackCenter := trackWidth / 2
		for i := 0; i < 5; i++ {
			trackCenter += m.curves[i]
		}

		// Check if car is on road
		roadLeft := trackCenter - 12
		roadRight := trackCenter + 12
		carCenter := m.carX + carWidth/2

		// Tofu damage based on position and speed
		if carCenter < roadLeft+3 || carCenter > roadRight-3 {
			// Near edge - tofu damage
			damage := m.speed * 0.5
			if m.drifting {
				damage *= 0.3 // Drifting reduces damage
			}
			m.tofu -= damage
		}

		// Collision with guardrail
		if carCenter < roadLeft || carCenter > roadRight {
			m.tofu -= m.speed * 2
			m.speed *= 0.8
		}

		// Natural tofu stabilization
		if m.tofu < 100 && carCenter > roadLeft+5 && carCenter < roadRight-5 {
			m.tofu += 0.1
		}

		// Update eurobeat intensity based on speed
		if m.speed > 2.5 {
			m.eurobeat = 3
		} else if m.speed > 2.0 {
			m.eurobeat = 2
		} else if m.speed > 1.5 {
			m.eurobeat = 1
		} else {
			m.eurobeat = 0
		}

		// Check game over
		if m.tofu <= 0 {
			m.tofu = 0
			m.gameOver = true
			m.score = int(m.distance)
		}

		return m, tick()
	}

	return m, nil
}

func (m model) View() string {
	var s strings.Builder

	// Title
	s.WriteString(titleStyle.Render("  🚗 TOFU RUN - Mt. Akina 🗻"))
	s.WriteString("\n")

	// Eurobeat indicator
	euroText := ""
	switch m.eurobeat {
	case 1:
		euroText = "♪ eurobeat ♪"
	case 2:
		euroText = "♫ EUROBEAT ♫"
	case 3:
		euroText = euroStyle.Render("🔥 EUROBEAT INTENSIFIES 🔥")
	}
	if euroText != "" {
		s.WriteString(fmt.Sprintf("  %s\n", euroText))
	} else {
		s.WriteString("\n")
	}

	// Stats bar
	tofuBar := renderBar(int(m.tofu), 100, 20)
	tofuStyle := tofuGoodStyle
	if m.tofu < 30 {
		tofuStyle = tofuBadStyle
	}
	s.WriteString(fmt.Sprintf("  Tofu: %s %.0f%%\n", tofuStyle.Render(tofuBar), m.tofu))
	s.WriteString(fmt.Sprintf("  Speed: %.1f | Distance: %.0fm\n", m.speed, m.distance))
	s.WriteString("\n")

	// Render track
	for row := 0; row < trackHeight; row++ {
		// Calculate road position for this row
		trackCenter := trackWidth / 2
		for i := 0; i < row/2 && i < len(m.curves); i++ {
			trackCenter += m.curves[i]
		}

		roadLeft := trackCenter - 12
		roadRight := trackCenter + 12

		var line strings.Builder
		line.WriteString("  ") // Padding

		for col := 0; col < trackWidth; col++ {
			if col == roadLeft || col == roadRight {
				// Guardrail
				line.WriteString(guardrailStyle.Render("║"))
			} else if col > roadLeft && col < roadRight {
				// Road
				if col == trackCenter && row%2 == 0 {
					line.WriteString(roadStyle.Render("┊"))
				} else {
					line.WriteString(" ")
				}
			} else {
				// Off-road
				line.WriteString(roadStyle.Render("░"))
			}
		}

		// Draw car on bottom rows
		if row == trackHeight-2 {
			lineStr := line.String()
			carPos := m.carX + 2 // Account for padding
			car := carStyle.Render("[▄█▄]")
			
			// Insert car into line
			if carPos >= 0 && carPos < len(lineStr)-carWidth {
				s.WriteString(lineStr[:carPos])
				s.WriteString(car)
				s.WriteString(lineStr[carPos+carWidth:])
			} else {
				s.WriteString(lineStr)
			}
		} else {
			s.WriteString(line.String())
		}
		s.WriteString("\n")
	}

	// Controls
	s.WriteString("\n")
	if m.gameOver {
		s.WriteString(tofuBadStyle.Render("  💥 TOFU DESTROYED! 💥\n"))
		s.WriteString(fmt.Sprintf("  Final Score: %d meters\n", m.score))
		s.WriteString("  [R] Restart | [Q] Quit\n")
	} else {
		if m.drifting {
			s.WriteString(euroStyle.Render("  [DRIFTING]"))
		} else {
			s.WriteString("  ")
		}
		s.WriteString(" ← → Steer | ↑↓ Speed | SPACE Drift | Q Quit\n")
	}

	return s.String()
}

func renderBar(value, max, width int) string {
	filled := (value * width) / max
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}

func main() {
	rand.Seed(time.Now().UnixNano())
	
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}
