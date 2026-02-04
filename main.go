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
	roadWidth   = 20
)

// Styles
var (
	carStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6600")).Bold(true)
	roadStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#444444"))
	guardrailStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFF00"))
	offroadStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#225522"))
	tofuGoodStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00"))
	tofuBadStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000"))
	titleStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFF00")).Bold(true)
	euroStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF00FF")).Bold(true)
)

type model struct {
	carX        int     // Car position (0 to trackWidth)
	tofu        float64 // Tofu integrity (0-100)
	speed       float64 // Current speed
	distance    float64 // Distance traveled
	trackOffset int     // For scrolling effect
	curves      []int   // Track curve offsets per row
	drifting    bool
	gameOver    bool
	score       int
	eurobeat    int // Eurobeat intensity (0-3)
}

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Millisecond*80, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func initialModel() model {
	curves := make([]int, trackHeight+20)
	center := 0
	for i := range curves {
		// Gradual curves
		center += rand.Intn(3) - 1
		if center > 8 {
			center = 8
		}
		if center < -8 {
			center = -8
		}
		curves[i] = center
	}

	return model{
		carX:   trackWidth / 2,
		tofu:   100,
		speed:  1.0,
		curves: curves,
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
		case "left", "a", "h":
			m.carX -= 3
			if m.carX < 2 {
				m.carX = 2
			}
		case "right", "d", "l":
			m.carX += 3
			if m.carX > trackWidth-3 {
				m.carX = trackWidth - 3
			}
		case "up", "w", "k":
			m.speed += 0.3
			if m.speed > 3.0 {
				m.speed = 3.0
			}
		case "down", "s", "j":
			m.speed -= 0.3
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
		m.distance += m.speed * 2
		m.trackOffset++

		// Generate new curve section
		if m.trackOffset%2 == 0 {
			last := m.curves[len(m.curves)-1]
			newCurve := last + rand.Intn(3) - 1
			if newCurve > 8 {
				newCurve = 8
			}
			if newCurve < -8 {
				newCurve = -8
			}
			m.curves = append(m.curves[1:], newCurve)
		}

		// Get road position at car's row
		curveAtCar := m.curves[trackHeight-3]
		roadCenter := trackWidth/2 + curveAtCar
		roadLeft := roadCenter - roadWidth/2
		roadRight := roadCenter + roadWidth/2

		// Check if car is on road
		carLeft := m.carX - 2
		carRight := m.carX + 2

		// Tofu damage based on position
		if carLeft < roadLeft || carRight > roadRight {
			// Off road - heavy damage
			damage := m.speed * 1.5
			if m.drifting {
				damage *= 0.5
			}
			m.tofu -= damage
		} else if carLeft < roadLeft+3 || carRight > roadRight-3 {
			// Near edge - light damage
			damage := m.speed * 0.3
			if m.drifting {
				damage *= 0.3
			}
			m.tofu -= damage
		} else {
			// Safe - recover slowly
			if m.tofu < 100 {
				m.tofu += 0.1
			}
		}

		// Clamp tofu
		if m.tofu > 100 {
			m.tofu = 100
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
	s.WriteString("\n")
	s.WriteString(titleStyle.Render("    🚗 TOFU RUN - Mt. Akina 🗻"))
	s.WriteString("\n\n")

	// Eurobeat indicator
	switch m.eurobeat {
	case 1:
		s.WriteString("    ♪ eurobeat ♪\n")
	case 2:
		s.WriteString("    ♫ EUROBEAT ♫\n")
	case 3:
		s.WriteString(euroStyle.Render("    🔥 EUROBEAT INTENSIFIES 🔥"))
		s.WriteString("\n")
	default:
		s.WriteString("\n")
	}

	// Stats bar
	tofuBar := renderBar(int(m.tofu), 100, 20)
	tofuColor := tofuGoodStyle
	if m.tofu < 30 {
		tofuColor = tofuBadStyle
	}
	s.WriteString(fmt.Sprintf("    Tofu: %s %.0f%%\n", tofuColor.Render(tofuBar), m.tofu))
	s.WriteString(fmt.Sprintf("    Speed: %.1f | Distance: %.0fm", m.speed, m.distance))
	if m.drifting {
		s.WriteString(euroStyle.Render(" [DRIFT]"))
	}
	s.WriteString("\n\n")

	// Render track
	carRow := trackHeight - 3

	for row := 0; row < trackHeight; row++ {
		curveOffset := m.curves[row]
		roadCenter := trackWidth/2 + curveOffset
		roadLeft := roadCenter - roadWidth/2
		roadRight := roadCenter + roadWidth/2

		s.WriteString("    ") // Left padding

		for col := 0; col < trackWidth; col++ {
			// Check if car is here
			if row == carRow && col >= m.carX-2 && col <= m.carX+2 {
				carPart := col - (m.carX - 2)
				carChars := []string{"[", "▄", "█", "▄", "]"}
				s.WriteString(carStyle.Render(carChars[carPart]))
				continue
			}

			// Draw track
			if col == roadLeft || col == roadRight {
				s.WriteString(guardrailStyle.Render("│"))
			} else if col > roadLeft && col < roadRight {
				// Road surface
				if col == roadCenter && (row+m.trackOffset)%3 == 0 {
					s.WriteString(roadStyle.Render("┊"))
				} else {
					s.WriteString(" ")
				}
			} else {
				// Off-road
				s.WriteString(offroadStyle.Render("▒"))
			}
		}
		s.WriteString("\n")
	}

	// Controls / Game over
	s.WriteString("\n")
	if m.gameOver {
		s.WriteString(tofuBadStyle.Render("    💥 TOFU DESTROYED! 💥\n"))
		s.WriteString(fmt.Sprintf("    Final Score: %d meters\n\n", m.score))
		s.WriteString("    [R] Restart | [Q] Quit\n")
	} else {
		s.WriteString("    ← → Steer | ↑↓ Speed | SPACE Drift | Q Quit\n")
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
