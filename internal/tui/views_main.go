package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

const asciiBanner = `
 ██╗███╗   ███╗ █████╗ ██╗     ██╗██████╗ ████████╗██╗    ██╗
 ██║████╗ ████║██╔══██╗██║     ██║██╔══██╗╚══██╔══╝██║    ██║
 ██║██╔████╔██║███████║██║     ██║██████╔╝   ██║   ██║ █╗ ██║
 ██║██║╚██╔╝██║██╔══██║██║     ██║██╔══██╗   ██║   ██║███╗██║
 ██║██║ ╚═╝ ██║██║  ██║███████╗██║██████╔╝   ██║   ╚███╔███╔╝
 ╚═╝╚═╝     ╚═╝╚═╝  ╚═╝╚══════╝╚═╝╚═════╝    ╚═╝    ╚══╝╚══╝`

func (m *Model) renderOverview(width int) string {
	s := m.styles
	p := m.profile

	// Local time in IST
	loc, err := time.LoadLocation(p.Timezone)
	if err != nil {
		loc = time.FixedZone("IST", 5*3600+30*60)
	}
	localClock := time.Now().In(loc).Format("15:04:05 MST")

	// Banner (compact fallback on very narrow screens)
	var bannerBlock string
	if width >= 72 {
		bannerBlock = s.R.NewStyle().Foreground(s.Theme.Primary).Bold(true).Render(strings.TrimPrefix(asciiBanner, "\n"))
	} else {
		bannerBlock = s.Title.Render("IMALIBTW // " + p.Name)
	}

	// Animated reveal of tagline
	tagline := p.Tagline
	if m.introTick < len(tagline) {
		tagline = tagline[:m.introTick] + "▌"
	}

	statusRow := lipgloss.JoinHorizontal(
		lipgloss.Center,
		s.BadgeSuccess.Render("● "+p.Availability),
		"  ",
		s.Badge.Render("📍 "+p.Location+" ("+localClock+")"),
		"  ",
		s.BadgeAccent.Render(fmt.Sprintf("Visitor #%d", m.visitorCount)),
	)

	hero := s.CardHighlight.Width(maxInt(40, width-2)).Render(
		lipgloss.JoinVertical(
			lipgloss.Left,
			bannerBlock,
			"",
			s.Title.Render(p.Name)+"  "+s.Muted.Render("@"+p.Handle),
			s.Text.Width(maxInt(36, width-8)).Render(tagline),
			"",
			statusRow,
		),
	)

	// Left card: Education + Highlights
	var hl strings.Builder
	for _, h := range p.Highlights {
		hl.WriteString(s.KeyHint.Render("▸ ") + s.Text.Render(h) + "\n")
	}

	leftContent := lipgloss.JoinVertical(
		lipgloss.Left,
		s.Subtitle.Render("EDUCATION"),
		s.Text.Bold(true).Render(p.Education.Degree),
		s.Muted.Render(p.Education.Institution),
		s.Text.Render(fmt.Sprintf("%s  •  CGPA: %s", p.Education.Period, s.Success.Render(p.Education.CGPA))),
		"",
		s.Subtitle.Render("KEY HIGHLIGHTS"),
		strings.TrimSuffix(hl.String(), "\n"),
	)

	// Right card: Direct Links + Power Shortcuts
	linksBlock := lipgloss.JoinVertical(
		lipgloss.Left,
		s.Subtitle.Render("CONNECT (Ctrl+Click Links)"),
		s.KeyHint.Render("Web      ")+s.Text.Render(Hyperlink(p.Website, p.Website)),
		s.KeyHint.Render("Hire Me  ")+s.Text.Render(Hyperlink(p.BookingURL, p.BookingURL)),
		s.KeyHint.Render("GitHub   ")+s.Text.Render(Hyperlink(p.GitHubURL, "github.com/"+p.GitHubUsername)),
		s.KeyHint.Render("LinkedIn ")+s.Text.Render(Hyperlink(p.LinkedInURL, "in/aliasgarlakkadghat")),
		s.KeyHint.Render("Email    ")+s.Text.Render(Hyperlink("mailto:"+p.Email, p.Email)),
		"",
		s.Subtitle.Render("INTERACTIVE FEATURES"),
		s.KeyHint.Render("[5] AI Chat     ")+s.Muted.Render("Ask Gemini or test Client Project-Fit"),
		s.KeyHint.Render("[6] Hire Me     ")+s.Muted.Render("Send a brief directly to Aliasgar"),
		s.KeyHint.Render("[q] QR Code     ")+s.Muted.Render("Scan to open booking / portfolio"),
		s.KeyHint.Render("[t] Theme       ")+s.Muted.Render("Cycle 4 terminal color themes"),
		s.KeyHint.Render("[g] Snake       ")+s.Muted.Render("Play hidden terminal Snake game"),
	)

	if width >= 96 {
		half := (width - 4) / 2
		leftCard := s.Card.Width(half).Render(leftContent)
		rightCard := s.Card.Width(width - half - 4).Render(linksBlock)
		return lipgloss.JoinVertical(lipgloss.Left, hero, "", lipgloss.JoinHorizontal(lipgloss.Top, leftCard, "  ", rightCard))
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		hero,
		"",
		s.Card.Width(maxInt(40, width-2)).Render(leftContent),
		"",
		s.Card.Width(maxInt(40, width-2)).Render(linksBlock),
	)
}

func (m *Model) renderProjects(width int) string {
	s := m.styles
	projects := m.profile.Projects
	if len(projects) == 0 {
		return s.Muted.Render("No projects configured.")
	}
	if m.projectIdx >= len(projects) {
		m.projectIdx = 0
	}

	var listItems []string
	listItems = append(listItems, s.Subtitle.Render("PROJECTS (↑/↓)"), "")
	for i, pr := range projects {
		label := fmt.Sprintf("%d. %s", i+1, pr.Name)
		if i == m.projectIdx {
			listItems = append(listItems, s.ListSelected.Render(label))
		} else {
			listItems = append(listItems, s.ListNormal.Render(label))
		}
	}

	sel := projects[m.projectIdx]
	var bullets strings.Builder
	for _, b := range sel.Highlights {
		bullets.WriteString(s.KeyHint.Render("• ") + s.Text.Render(b) + "\n")
	}

	var techPills []string
	for _, t := range sel.Tech {
		techPills = append(techPills, s.Badge.Render(t))
	}

	var linkLines []string
	if sel.LiveURL != "" {
		linkLines = append(linkLines, s.KeyHint.Render("Live: ")+s.Text.Render(Hyperlink(sel.LiveURL, sel.LiveURL)))
	}
	if sel.RepoURL != "" {
		linkLines = append(linkLines, s.KeyHint.Render("Repo: ")+s.Text.Render(Hyperlink(sel.RepoURL, sel.RepoURL)))
	}

	detailWidth := maxInt(40, width-36)
	if width < 84 {
		detailWidth = maxInt(40, width-6)
	}

	detailBody := lipgloss.JoinVertical(
		lipgloss.Left,
		s.Title.Render(sel.Name),
		s.Subtitle.Render(sel.Subtitle),
		"",
		s.Text.Width(detailWidth-6).Render(sel.Summary),
		"",
		s.Subtitle.Render("ENGINEERING IMPACT"),
		s.Text.Width(detailWidth-6).Render(strings.TrimSuffix(bullets.String(), "\n")),
		"",
		s.Subtitle.Render("TECH STACK"),
		s.R.NewStyle().Width(detailWidth-6).Render(strings.Join(techPills, " ")),
		"",
		strings.Join(linkLines, "\n"),
	)

	if width >= 84 {
		leftPane := s.Card.Width(30).Render(strings.Join(listItems, "\n"))
		rightPane := s.CardHighlight.Width(width - 34).Render(detailBody)
		return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, "  ", rightPane)
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		s.Card.Width(maxInt(40, width-2)).Render(strings.Join(listItems, "\n")),
		"",
		s.CardHighlight.Width(maxInt(40, width-2)).Render(detailBody),
	)
}

func (m *Model) renderExperience(width int) string {
	s := m.styles
	exps := m.profile.Experience
	if len(exps) == 0 {
		return s.Muted.Render("No experience configured.")
	}
	if m.expIdx >= len(exps) {
		m.expIdx = 0
	}

	var listItems []string
	listItems = append(listItems, s.Subtitle.Render("TIMELINE (↑/↓)"), "")
	for i, e := range exps {
		label := e.Organization
		if len(label) > 26 {
			label = label[:23] + "..."
		}
		if i == m.expIdx {
			listItems = append(listItems, s.ListSelected.Render(label))
		} else {
			listItems = append(listItems, s.ListNormal.Render(label))
		}
	}

	sel := exps[m.expIdx]
	detailWidth := maxInt(40, width-38)
	if width < 84 {
		detailWidth = maxInt(40, width-6)
	}

	var bullets strings.Builder
	for _, b := range sel.Bullets {
		bullets.WriteString(s.KeyHint.Render("▸ ") + s.Text.Render(b) + "\n\n")
	}

	detailBody := lipgloss.JoinVertical(
		lipgloss.Left,
		s.Title.Render(sel.Role),
		s.Subtitle.Render(sel.Organization)+"  "+s.BadgeAccent.Render(sel.Type),
		s.Muted.Render(fmt.Sprintf("%s  •  %s", sel.Period, sel.Location)),
		"",
		s.Text.Width(detailWidth-6).Render(strings.TrimSpace(bullets.String())),
	)

	if width >= 84 {
		leftPane := s.Card.Width(32).Render(strings.Join(listItems, "\n"))
		rightPane := s.CardHighlight.Width(width - 36).Render(detailBody)
		return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, "  ", rightPane)
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		s.Card.Width(maxInt(40, width-2)).Render(strings.Join(listItems, "\n")),
		"",
		s.CardHighlight.Width(maxInt(40, width-2)).Render(detailBody),
	)
}

func (m *Model) renderSkillsAndGitHub(width int) string {
	s := m.styles

	// Skills card
	var skillLines []string
	skillLines = append(skillLines, s.Title.Render("TECHNICAL STACK"), "")
	for _, grp := range m.profile.Skills {
		var pills []string
		for _, item := range grp.Items {
			pills = append(pills, s.Badge.Render(item))
		}
		skillLines = append(skillLines,
			s.Subtitle.Render(grp.Category),
			s.R.NewStyle().Width(maxInt(36, width-10)).Render(strings.Join(pills, " ")),
			"",
		)
	}
	skillsCard := s.Card.Width(maxInt(40, width-2)).Render(strings.TrimSpace(strings.Join(skillLines, "\n")))

	// Live GitHub Card
	gh := m.githubStats
	var ghBody string
	if m.githubLoading {
		ghBody = s.Muted.Render(m.spinner.View() + " Fetching live GitHub telemetry for @" + m.profile.GitHubUsername + "...")
	} else if gh.Err != nil {
		ghBody = s.Error.Render("GitHub fetch error: "+gh.Err.Error()) + "\n" + s.Muted.Render("Press 'r' to retry.")
	} else {
		metrics := lipgloss.JoinHorizontal(
			lipgloss.Center,
			s.BadgeAccent.Render(fmt.Sprintf("Repos: %d", gh.PublicRepos)),
			"  ",
			s.Badge.Render(fmt.Sprintf("Followers: %d", gh.Followers)),
			"  ",
			s.BadgeSuccess.Render(fmt.Sprintf("Last Year: %d contribs", gh.TotalContribsYear)),
			"  ",
			s.Muted.Render("[r] refresh"),
		)

		heatmap := renderHeatmap(s, gh.ContribLevels)

		var activityLines []string
		activityLines = append(activityLines, s.Subtitle.Render("RECENT ACTIVITY"))
		if len(gh.RecentEvents) == 0 {
			activityLines = append(activityLines, s.Muted.Render("No recent public events."))
		} else {
			for _, ev := range gh.RecentEvents {
				activityLines = append(activityLines, fmt.Sprintf(
					"%s %s %s",
					s.KeyHint.Render("•"),
					s.Text.Render(ev.Summary+" → "+ev.Repo),
					s.Muted.Render("("+ev.CreatedAt.Format("Jan 02")+")"),
				))
			}
		}

		ghBody = lipgloss.JoinVertical(
			lipgloss.Left,
			s.Title.Render("LIVE GITHUB TELEMETRY — @"+gh.Username),
			"",
			metrics,
			"",
			s.Subtitle.Render("CONTRIBUTION HEATMAP (LAST 20 WEEKS)"),
			heatmap,
			"",
			strings.Join(activityLines, "\n"),
		)
	}

	ghCard := s.CardHighlight.Width(maxInt(40, width-2)).Render(ghBody)
	return lipgloss.JoinVertical(lipgloss.Left, ghCard, "", skillsCard)
}

func renderHeatmap(s Styles, levels []int) string {
	if len(levels) == 0 {
		return s.Muted.Render("Contribution graph unavailable right now.")
	}
	weeks := len(levels) / 7
	if weeks == 0 {
		return s.Muted.Render("Not enough contribution data.")
	}

	chars := [5]string{"░", "▒", "▓", "█", "█"}
	dayLabels := [7]string{"Sun", "   ", "Tue", "   ", "Thu", "   ", "Sat"}

	var rows []string
	for day := 0; day < 7; day++ {
		var row strings.Builder
		row.WriteString(s.Muted.Render(dayLabels[day] + " "))
		for w := 0; w < weeks; w++ {
			idx := w*7 + day
			lvl := 0
			if idx < len(levels) {
				lvl = levels[idx]
			}
			if lvl < 0 {
				lvl = 0
			}
			if lvl > 4 {
				lvl = 4
			}
			cell := s.R.NewStyle().Foreground(s.Theme.HeatLevels[lvl]).Render(chars[lvl] + " ")
			row.WriteString(cell)
		}
		rows = append(rows, row.String())
	}

	legend := s.Muted.Render("    Less ") +
		s.R.NewStyle().Foreground(s.Theme.HeatLevels[0]).Render("░ ") +
		s.R.NewStyle().Foreground(s.Theme.HeatLevels[1]).Render("▒ ") +
		s.R.NewStyle().Foreground(s.Theme.HeatLevels[2]).Render("▓ ") +
		s.R.NewStyle().Foreground(s.Theme.HeatLevels[3]).Render("█ ") +
		s.R.NewStyle().Foreground(s.Theme.HeatLevels[4]).Render("█ ") +
		s.Muted.Render("More")

	rows = append(rows, legend)
	return strings.Join(rows, "\n")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
