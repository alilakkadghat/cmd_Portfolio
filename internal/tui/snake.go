package tui

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type point struct {
	x, y int
}

type snakeTickMsg time.Time

type snakeGame struct {
	width     int
	height    int
	body      []point
	dir       point
	nextDir   point
	food      point
	score     int
	highScore int
	gameOver  bool
	rng       *rand.Rand
}

func newSnakeGame() snakeGame {
	g := snakeGame{
		width:  28,
		height: 14,
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	g.reset()
	return g
}

func (g *snakeGame) reset() {
	cx, cy := g.width/2, g.height/2
	g.body = []point{{cx, cy}, {cx - 1, cy}, {cx - 2, cy}}
	g.dir = point{1, 0}
	g.nextDir = point{1, 0}
	g.score = 0
	g.gameOver = false
	g.spawnFood()
}

func (g *snakeGame) spawnFood() {
	for tries := 0; tries < 200; tries++ {
		p := point{g.rng.Intn(g.width), g.rng.Intn(g.height)}
		if !g.occupies(p) {
			g.food = p
			return
		}
	}
}

func (g *snakeGame) occupies(p point) bool {
	for _, seg := range g.body {
		if seg == p {
			return true
		}
	}
	return false
}

func (g *snakeGame) setDir(d point) {
	// Prevent 180-degree reversal into self
	if g.dir.x+d.x == 0 && g.dir.y+d.y == 0 {
		return
	}
	g.nextDir = d
}

func (g *snakeGame) step() {
	if g.gameOver {
		return
	}
	g.dir = g.nextDir
	head := g.body[0]
	next := point{head.x + g.dir.x, head.y + g.dir.y}

	if next.x < 0 || next.x >= g.width || next.y < 0 || next.y >= g.height || g.occupies(next) {
		g.gameOver = true
		if g.score > g.highScore {
			g.highScore = g.score
		}
		return
	}

	g.body = append([]point{next}, g.body...)
	if next == g.food {
		g.score += 10
		if g.score > g.highScore {
			g.highScore = g.score
		}
		g.spawnFood()
	} else {
		g.body = g.body[:len(g.body)-1]
	}
}

func snakeTickCmd() tea.Cmd {
	return tea.Tick(110*time.Millisecond, func(t time.Time) tea.Msg {
		return snakeTickMsg(t)
	})
}

func (g *snakeGame) render(s Styles) string {
	headStyle := s.R.NewStyle().Foreground(s.Theme.Primary).Bold(true)
	bodyStyle := s.R.NewStyle().Foreground(s.Theme.Success)
	foodStyle := s.R.NewStyle().Foreground(s.Theme.Danger).Bold(true)
	emptyStyle := s.R.NewStyle().Foreground(s.Theme.Border)

	grid := make([][]string, g.height)
	for y := 0; y < g.height; y++ {
		grid[y] = make([]string, g.width)
		for x := 0; x < g.width; x++ {
			grid[y][x] = emptyStyle.Render("· ")
		}
	}

	grid[g.food.y][g.food.x] = foodStyle.Render("◆ ")
	for i, seg := range g.body {
		if i == 0 {
			grid[seg.y][seg.x] = headStyle.Render("██")
		} else {
			grid[seg.y][seg.x] = bodyStyle.Render("▓▓")
		}
	}

	var rows []string
	for y := 0; y < g.height; y++ {
		rows = append(rows, strings.Join(grid[y], ""))
	}

	board := s.R.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Theme.Primary).
		Render(strings.Join(rows, "\n"))

	header := fmt.Sprintf(
		"%s   %s   %s",
		s.Title.Render("SNAKE // EASTER EGG"),
		s.BadgeSuccess.Render(fmt.Sprintf("SCORE: %d", g.score)),
		s.Badge.Render(fmt.Sprintf("BEST: %d", g.highScore)),
	)

	status := s.Muted.Render("Arrows / WASD to steer  •  r to restart  •  Esc to return")
	if g.gameOver {
		status = s.Error.Render("GAME OVER!") + "  " + s.Text.Render("Press ") + s.KeyHint.Render("r") + s.Text.Render(" to play again or ") + s.KeyHint.Render("Esc") + s.Text.Render(" to exit")
	}

	return s.CardHighlight.Render(
		lipgloss.JoinVertical(lipgloss.Center, header, "", board, "", status),
	)
}
