package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

type Theme struct {
	Name       string
	Primary    lipgloss.Color
	Secondary  lipgloss.Color
	Accent     lipgloss.Color
	Success    lipgloss.Color
	Warning    lipgloss.Color
	Danger     lipgloss.Color
	Text       lipgloss.Color
	Muted      lipgloss.Color
	Border     lipgloss.Color
	Surface    lipgloss.Color
	HeatLevels [5]lipgloss.Color
}

var Themes = []Theme{
	{
		Name:       "Cyber Cyan",
		Primary:    lipgloss.Color("#00E5FF"),
		Secondary:  lipgloss.Color("#A855F7"),
		Accent:     lipgloss.Color("#38BDF8"),
		Success:    lipgloss.Color("#10B981"),
		Warning:    lipgloss.Color("#F59E0B"),
		Danger:     lipgloss.Color("#F43F5E"),
		Text:       lipgloss.Color("#F1F5F9"),
		Muted:      lipgloss.Color("#64748B"),
		Border:     lipgloss.Color("#334155"),
		Surface:    lipgloss.Color("#0F172A"),
		HeatLevels: [5]lipgloss.Color{"#1E293B", "#0E4429", "#006D32", "#26A641", "#39D353"},
	},
	{
		Name:       "Dracula",
		Primary:    lipgloss.Color("#BD93F9"),
		Secondary:  lipgloss.Color("#FF79C6"),
		Accent:     lipgloss.Color("#8BE9FD"),
		Success:    lipgloss.Color("#50FA7B"),
		Warning:    lipgloss.Color("#FFB86C"),
		Danger:     lipgloss.Color("#FF5555"),
		Text:       lipgloss.Color("#F8F8F2"),
		Muted:      lipgloss.Color("#6272A4"),
		Border:     lipgloss.Color("#44475A"),
		Surface:    lipgloss.Color("#282A36"),
		HeatLevels: [5]lipgloss.Color{"#343746", "#5B3E8C", "#8A5CF6", "#BD93F9", "#FF79C6"},
	},
	{
		Name:       "Amber CRT",
		Primary:    lipgloss.Color("#FFB000"),
		Secondary:  lipgloss.Color("#F97316"),
		Accent:     lipgloss.Color("#FDE68A"),
		Success:    lipgloss.Color("#84CC16"),
		Warning:    lipgloss.Color("#FACC15"),
		Danger:     lipgloss.Color("#EF4444"),
		Text:       lipgloss.Color("#FEF3C7"),
		Muted:      lipgloss.Color("#92400E"),
		Border:     lipgloss.Color("#78350F"),
		Surface:    lipgloss.Color("#1C1308"),
		HeatLevels: [5]lipgloss.Color{"#291B0E", "#78350F", "#B45309", "#F59E0B", "#FDE047"},
	},
	{
		Name:       "Matrix",
		Primary:    lipgloss.Color("#00FF66"),
		Secondary:  lipgloss.Color("#4ADE80"),
		Accent:     lipgloss.Color("#86EFAC"),
		Success:    lipgloss.Color("#22C55E"),
		Warning:    lipgloss.Color("#FACC15"),
		Danger:     lipgloss.Color("#EF4444"),
		Text:       lipgloss.Color("#DCFCE7"),
		Muted:      lipgloss.Color("#166534"),
		Border:     lipgloss.Color("#14532D"),
		Surface:    lipgloss.Color("#05140A"),
		HeatLevels: [5]lipgloss.Color{"#0B2413", "#14532D", "#15803D", "#22C55E", "#4ADE80"},
	},
}

type Styles struct {
	R             *lipgloss.Renderer
	Theme         Theme
	AppHeader     lipgloss.Style
	TabActive     lipgloss.Style
	TabInactive   lipgloss.Style
	Card          lipgloss.Style
	CardHighlight lipgloss.Style
	Title         lipgloss.Style
	Subtitle      lipgloss.Style
	Text          lipgloss.Style
	Muted         lipgloss.Style
	Badge         lipgloss.Style
	BadgeSuccess  lipgloss.Style
	BadgeAccent   lipgloss.Style
	Footer        lipgloss.Style
	KeyHint       lipgloss.Style
	ListSelected  lipgloss.Style
	ListNormal    lipgloss.Style
	Error         lipgloss.Style
	Success       lipgloss.Style
}

func NewStyles(r *lipgloss.Renderer, t Theme) Styles {
	if r == nil {
		r = lipgloss.DefaultRenderer()
	}
	return Styles{
		R:     r,
		Theme: t,
		AppHeader: r.NewStyle().
			Bold(true).
			Foreground(t.Primary),
		TabActive: r.NewStyle().
			Bold(true).
			Foreground(t.Surface).
			Background(t.Primary).
			Padding(0, 1),
		TabInactive: r.NewStyle().
			Foreground(t.Muted).
			Padding(0, 1),
		Card: r.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.Border).
			Padding(1, 2),
		CardHighlight: r.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.Primary).
			Padding(1, 2),
		Title: r.NewStyle().
			Bold(true).
			Foreground(t.Primary),
		Subtitle: r.NewStyle().
			Bold(true).
			Foreground(t.Secondary),
		Text: r.NewStyle().
			Foreground(t.Text),
		Muted: r.NewStyle().
			Foreground(t.Muted),
		Badge: r.NewStyle().
			Foreground(t.Accent).
			Border(lipgloss.NormalBorder(), false, false, false, false).
			Background(t.Border).
			Padding(0, 1),
		BadgeSuccess: r.NewStyle().
			Bold(true).
			Foreground(t.Surface).
			Background(t.Success).
			Padding(0, 1),
		BadgeAccent: r.NewStyle().
			Bold(true).
			Foreground(t.Surface).
			Background(t.Secondary).
			Padding(0, 1),
		Footer: r.NewStyle().
			Foreground(t.Muted).
			Padding(0, 1),
		KeyHint: r.NewStyle().
			Bold(true).
			Foreground(t.Primary),
		ListSelected: r.NewStyle().
			Bold(true).
			Foreground(t.Primary).
			Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(t.Primary).
			PaddingLeft(1),
		ListNormal: r.NewStyle().
			Foreground(t.Text).
			PaddingLeft(2),
		Error: r.NewStyle().
			Bold(true).
			Foreground(t.Danger),
		Success: r.NewStyle().
			Bold(true).
			Foreground(t.Success),
	}
}

// Hyperlink wraps text in an OSC 8 clickable terminal hyperlink.
func Hyperlink(url, label string) string {
	if url == "" {
		return label
	}
	return fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", url, label)
}
