package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *Model) renderChat(width int) string {
	s := m.styles

	modeBadge := s.Badge.Render("MODE: Q&A ASSISTANT")
	modeHint := "Press Ctrl+F for Client Project-Fit Advisor"
	if m.projectFitMode {
		modeBadge = s.BadgeAccent.Render("MODE: CLIENT PROJECT-FIT ADVISOR")
		modeHint = "Describe your project & stack — AI evaluates fit with Aliasgar! (Ctrl+F for Q&A)"
	}

	header := lipgloss.JoinVertical(
		lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Center, s.Title.Render("GEMINI AI ASSISTANT"), "  ", modeBadge),
		s.Muted.Render(modeHint),
	)

	// Conversation log
	chatWidth := maxInt(36, width-10)
	var conv strings.Builder
	if len(m.chatHistory) == 0 && !m.chatStreaming {
		conv.WriteString(s.Subtitle.Render("TRY ASKING:") + "\n")
		if m.projectFitMode {
			conv.WriteString(s.KeyHint.Render("  [Alt+1] ") + s.Text.Render("We need a LangGraph + FastAPI AI agent pipeline for our SaaS.") + "\n")
			conv.WriteString(s.KeyHint.Render("  [Alt+2] ") + s.Text.Render("Looking for a Data Engineer to build a Databricks + dbt Lakehouse.") + "\n")
			conv.WriteString(s.KeyHint.Render("  [Alt+3] ") + s.Text.Render("Can Aliasgar build a full-stack Next.js + PostgreSQL MVP in 4 weeks?") + "\n")
		} else {
			conv.WriteString(s.KeyHint.Render("  [Alt+1] ") + s.Text.Render("Tell me about Aliasgar's AI & agentic workflow projects.") + "\n")
			conv.WriteString(s.KeyHint.Render("  [Alt+2] ") + s.Text.Render("What is his Jaslok Hospital research about?") + "\n")
			conv.WriteString(s.KeyHint.Render("  [Alt+3] ") + s.Text.Render("How can I hire Aliasgar or book a call?") + "\n")
		}
	} else {
		// Show last 8 messages to keep viewport crisp
		start := 0
		if len(m.chatHistory) > 8 {
			start = len(m.chatHistory) - 8
		}
		for _, msg := range m.chatHistory[start:] {
			if msg.Role == "user" {
				conv.WriteString(s.KeyHint.Render("You › ") + s.Text.Width(chatWidth-6).Render(msg.Text) + "\n\n")
			} else {
				conv.WriteString(s.Subtitle.Render("Ali AI › ") + s.Text.Width(chatWidth-9).Render(msg.Text) + "\n\n")
			}
		}
		if m.chatStreaming {
			streamText := m.chatStreamBuf
			if streamText == "" {
				streamText = m.spinner.View() + " Thinking..."
			} else {
				streamText += "▌"
			}
			conv.WriteString(s.Subtitle.Render("Ali AI › ") + s.Text.Width(chatWidth-9).Render(streamText) + "\n")
		}
	}

	if m.chatErr != "" {
		conv.WriteString("\n" + s.Error.Render("Error: "+m.chatErr))
	}

	chatBox := s.Card.Width(maxInt(40, width-2)).Render(strings.TrimSpace(conv.String()))

	inputStyle := s.Card
	if m.chatInput.Focused() {
		inputStyle = s.CardHighlight
	}
	inputBox := inputStyle.Width(maxInt(40, width-2)).Render(
		lipgloss.JoinVertical(
			lipgloss.Left,
			m.chatInput.View(),
			s.Muted.Render("Enter: send  •  Ctrl+F: toggle Project-Fit mode  •  Ctrl+L: clear  •  Esc: unfocus to switch tabs"),
		),
	)

	return lipgloss.JoinVertical(lipgloss.Left, header, "", chatBox, "", inputBox)
}

func (m *Model) renderHireMe(width int) string {
	s := m.styles
	p := m.profile

	webhookNote := s.BadgeSuccess.Render("INSTANT ALERT ACTIVE")
	if !m.notifier.HasWebhook() {
		webhookNote = s.Badge.Render("SAVED TO SERVER INBOX")
	}

	header := lipgloss.JoinVertical(
		lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Center, s.Title.Render("HIRE ME // START A PROJECT"), "  ", webhookNote),
		s.Text.Render("Send a project brief right from your terminal, or book directly at "+Hyperlink(p.BookingURL, p.BookingURL)),
	)

	fieldStyle := func(idx int, label, view string) string {
		l := s.Muted.Render(label)
		if m.hireFocus == idx && m.hireEditing {
			l = s.KeyHint.Render("▸ " + label)
		}
		return l + "\n" + view
	}

	submitBtn := s.Badge.Render("  [ Ctrl+S ] Send Project Brief  ")
	if m.hireFocus == 4 && m.hireEditing {
		submitBtn = s.BadgeSuccess.Render("▸ [ Enter / Ctrl+S ] Send Project Brief ")
	}
	if m.hireSubmitting {
		submitBtn = s.BadgeAccent.Render(m.spinner.View() + " Sending inquiry...")
	}

	var statusLine string
	if m.hireErr != "" {
		statusLine = s.Error.Render("✗ " + m.hireErr)
	} else if m.hireSuccess != "" {
		statusLine = s.Success.Render("✓ " + m.hireSuccess)
	}

	formBody := lipgloss.JoinVertical(
		lipgloss.Left,
		fieldStyle(0, "YOUR NAME *", m.hireName.View()),
		"",
		fieldStyle(1, "YOUR EMAIL *", m.hireEmail.View()),
		"",
		fieldStyle(2, "BUDGET / TIMELINE (optional)", m.hireBudget.View()),
		"",
		fieldStyle(3, "PROJECT BRIEF *", m.hireBrief.View()),
		"",
		submitBtn,
		"",
		statusLine,
		s.Muted.Render("Tab / Shift+Tab: next/prev field  •  Ctrl+S: submit  •  Esc: exit typing to switch tabs"),
	)

	formCard := s.CardHighlight.Width(maxInt(40, width-2)).Render(formBody)
	return lipgloss.JoinVertical(lipgloss.Left, header, "", formCard)
}

func (m *Model) renderGuestbook(width int) string {
	s := m.styles

	header := lipgloss.JoinVertical(
		lipgloss.Left,
		s.Title.Render("VISITOR GUESTBOOK"),
		s.Muted.Render("Leave a note for Aliasgar and future SSH visitors (persisted in SQLite)."),
	)

	// Sign form
	nameLabel := s.Muted.Render("Name:")
	msgLabel := s.Muted.Render("Note:")
	if m.gbEditing && m.gbFocus == 0 {
		nameLabel = s.KeyHint.Render("▸ Name:")
	}
	if m.gbEditing && m.gbFocus == 1 {
		msgLabel = s.KeyHint.Render("▸ Note:")
	}

	var status string
	if m.gbStatus != "" {
		status = "\n" + s.Success.Render(m.gbStatus)
	}
	if m.gbErr != "" {
		status = "\n" + s.Error.Render(m.gbErr)
	}

	formCard := s.CardHighlight.Width(maxInt(40, width-2)).Render(
		lipgloss.JoinVertical(
			lipgloss.Left,
			s.Subtitle.Render("SIGN THE GUESTBOOK")+"  "+s.Muted.Render("(Press 'i' or Enter to type, Tab to switch field, Esc to navigate)"),
			"",
			nameLabel+" "+m.gbName.View(),
			msgLabel+" "+m.gbMsg.View(),
			status,
		),
	)

	// Entries list
	var entries strings.Builder
	entries.WriteString(s.Subtitle.Render(fmt.Sprintf("RECENT SIGNATURES (%d)", len(m.guestbook))) + "\n\n")
	if len(m.guestbook) == 0 {
		entries.WriteString(s.Muted.Render("No entries yet — be the first to sign!"))
	} else {
		for _, e := range m.guestbook {
			entries.WriteString(fmt.Sprintf(
				"%s %s\n  %s\n\n",
				s.KeyHint.Render("@"+e.Author),
				s.Muted.Render("• "+e.CreatedAt.Format("Jan 02, 2006")),
				s.Text.Width(maxInt(34, width-10)).Render(e.Message),
			))
		}
	}

	listCard := s.Card.Width(maxInt(40, width-2)).Render(strings.TrimSpace(entries.String()))
	return lipgloss.JoinVertical(lipgloss.Left, header, "", formCard, "", listCard)
}

func (m *Model) renderQRModal() string {
	s := m.styles

	title := "SCAN TO BOOK A CALL / HIRE"
	url := m.profile.BookingURL
	qr := m.qrBooking
	if !m.qrShowBooking {
		title = "SCAN TO OPEN WEB PORTFOLIO"
		url = m.profile.Website
		qr = m.qrWebsite
	}

	qrStyled := s.R.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Render(qr)

	return s.CardHighlight.Render(
		lipgloss.JoinVertical(
			lipgloss.Center,
			s.Title.Render(title),
			s.Subtitle.Render(Hyperlink(url, url)),
			"",
			qrStyled,
			"",
			s.Muted.Render("Space: toggle Booking / Portfolio QR  •  q / Esc: close"),
		),
	)
}
