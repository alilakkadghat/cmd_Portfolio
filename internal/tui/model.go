package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/alilakkadghat/terminal-portfolio/internal/data"
	"github.com/alilakkadghat/terminal-portfolio/internal/services"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tabID int

const (
	tabOverview tabID = iota
	tabProjects
	tabExperience
	tabSkills
	tabChat
	tabHire
	tabGuestbook
)

var tabNames = []string{
	"1 Overview",
	"2 Projects",
	"3 Experience",
	"4 Skills+GH",
	"5 AI Chat",
	"6 Hire Me",
	"7 Guestbook",
}

// Async messages
type introTickMsg struct{}
type githubLoadedMsg services.GitHubStats
type guestbookLoadedMsg struct {
	entries []services.GuestbookEntry
	err     error
}
type chatChunkMsg struct {
	chunk services.StreamChunk
	ch    <-chan services.StreamChunk
}
type hireResultMsg struct {
	err          error
	notifiedLive bool
}

type Model struct {
	profile  *data.Profile
	store    *services.Store
	gemini   *services.GeminiService
	github   *services.GitHubService
	notifier *services.Notifier

	renderer   *lipgloss.Renderer
	themeIdx   int
	styles     Styles
	width      int
	height     int
	activeTab  tabID
	viewport   viewport.Model
	vpReady    bool
	spinner    spinner.Model
	introTick  int

	visitorCount int64

	// Projects & Experience selection
	projectIdx int
	expIdx     int

	// GitHub live data
	githubStats   services.GitHubStats
	githubLoading bool

	// AI Chat state
	chatInput      textinput.Model
	chatHistory    []services.ChatMessage
	chatStreaming  bool
	chatStreamBuf  string
	chatErr        string
	projectFitMode bool
	chatCancel     context.CancelFunc

	// Hire Me form state
	hireName       textinput.Model
	hireEmail      textinput.Model
	hireBudget     textinput.Model
	hireBrief      textarea.Model
	hireFocus      int
	hireEditing    bool
	hireSubmitting bool
	hireSuccess    string
	hireErr        string

	// Guestbook state
	guestbook []services.GuestbookEntry
	gbName    textinput.Model
	gbMsg     textinput.Model
	gbFocus   int
	gbEditing bool
	gbStatus  string
	gbErr     string

	// Modals & Easter Eggs
	showQR        bool
	qrShowBooking bool
	qrBooking     string
	qrWebsite     string
	showSnake     bool
	snake         snakeGame
}

func NewModel(
	renderer *lipgloss.Renderer,
	profile *data.Profile,
	store *services.Store,
	gemini *services.GeminiService,
	github *services.GitHubService,
	notifier *services.Notifier,
	width, height int,
) *Model {
	if width <= 0 {
		width = 100
	}
	if height <= 0 {
		height = 32
	}

	styles := NewStyles(renderer, Themes[0])

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = styles.R.NewStyle().Foreground(styles.Theme.Primary)

	// Chat input
	ci := textinput.New()
	ci.Placeholder = "Ask about Aliasgar's AI systems, projects, or describe your project..."
	ci.CharLimit = 300
	ci.Width = 60

	// Hire Me inputs
	hn := textinput.New()
	hn.Placeholder = "Jane Doe / Acme Corp"
	hn.CharLimit = 80
	hn.Width = 48

	he := textinput.New()
	he.Placeholder = "jane@company.com"
	he.CharLimit = 100
	he.Width = 48

	hb := textinput.New()
	hb.Placeholder = "e.g. $2k-$5k • 4 weeks • AI Agent / Data Pipeline"
	hb.CharLimit = 100
	hb.Width = 48

	hbr := textarea.New()
	hbr.Placeholder = "Tell Aliasgar what you're building and how he can help..."
	hbr.SetHeight(4)
	hbr.SetWidth(60)
	hbr.CharLimit = 800

	// Guestbook inputs
	gn := textinput.New()
	gn.Placeholder = "Your name or @handle"
	gn.CharLimit = 32
	gn.Width = 30

	gm := textinput.New()
	gm.Placeholder = "Drop a quick note and press Enter to sign..."
	gm.CharLimit = 180
	gm.Width = 54

	qrBook, _ := services.RenderTerminalQR(profile.BookingURL)
	qrWeb, _ := services.RenderTerminalQR(profile.Website)

	visits := int64(1)
	if store != nil {
		visits = store.IncrementVisits()
	}

	m := &Model{
		profile:       profile,
		store:         store,
		gemini:        gemini,
		github:        github,
		notifier:      notifier,
		renderer:      renderer,
		themeIdx:      0,
		styles:        styles,
		width:         width,
		height:        height,
		activeTab:     tabOverview,
		spinner:       sp,
		visitorCount:  visits,
		githubLoading: true,
		chatInput:     ci,
		hireName:      hn,
		hireEmail:     he,
		hireBudget:    hb,
		hireBrief:     hbr,
		gbName:        gn,
		gbMsg:         gm,
		qrShowBooking: true,
		qrBooking:     qrBook,
		qrWebsite:     qrWeb,
		snake:         newSnakeGame(),
	}

	m.initViewport()
	return m
}

func (m *Model) initViewport() {
	contentHeight := maxInt(10, m.height-6)
	contentWidth := maxInt(40, m.width-2)
	if !m.vpReady {
		m.viewport = viewport.New(contentWidth, contentHeight)
		m.vpReady = true
	} else {
		m.viewport.Width = contentWidth
		m.viewport.Height = contentHeight
	}
	m.chatInput.Width = maxInt(30, contentWidth-10)
	m.hireBrief.SetWidth(maxInt(34, contentWidth-10))
	m.gbMsg.Width = maxInt(30, contentWidth-18)
	m.syncViewportContent()
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		tea.Tick(30*time.Millisecond, func(time.Time) tea.Msg { return introTickMsg{} }),
		m.fetchGitHubCmd(),
		m.loadGuestbookCmd(),
	)
}

func (m *Model) fetchGitHubCmd() tea.Cmd {
	return func() tea.Msg {
		return githubLoadedMsg(m.github.GetStats())
	}
}

func (m *Model) loadGuestbookCmd() tea.Cmd {
	return func() tea.Msg {
		if m.store == nil {
			return guestbookLoadedMsg{}
		}
		entries, err := m.store.ListGuestbook(20)
		return guestbookLoadedMsg{entries: entries, err: err}
	}
}

func (m *Model) isTyping() bool {
	return (m.activeTab == tabChat && m.chatInput.Focused()) ||
		(m.activeTab == tabHire && m.hireEditing) ||
		(m.activeTab == tabGuestbook && m.gbEditing)
}

func (m *Model) blurAllInputs() {
	m.chatInput.Blur()
	m.hireName.Blur()
	m.hireEmail.Blur()
	m.hireBudget.Blur()
	m.hireBrief.Blur()
	m.hireEditing = false
	m.gbName.Blur()
	m.gbMsg.Blur()
	m.gbEditing = false
}

func (m *Model) switchTab(t tabID) {
	if t < tabOverview {
		t = tabGuestbook
	}
	if t > tabGuestbook {
		t = tabOverview
	}
	m.blurAllInputs()
	m.activeTab = t
	m.viewport.GotoTop()

	// Auto-focus input when entering interactive tabs for snappy UX
	switch t {
	case tabChat:
		m.chatInput.Focus()
	case tabHire:
		m.hireEditing = true
		m.hireFocus = 0
		m.focusHireField()
	}
	m.syncViewportContent()
}

func (m *Model) focusHireField() {
	m.hireName.Blur()
	m.hireEmail.Blur()
	m.hireBudget.Blur()
	m.hireBrief.Blur()
	switch m.hireFocus {
	case 0:
		m.hireName.Focus()
	case 1:
		m.hireEmail.Focus()
	case 2:
		m.hireBudget.Focus()
	case 3:
		m.hireBrief.Focus()
	}
}

func (m *Model) focusGuestbookField() {
	m.gbName.Blur()
	m.gbMsg.Blur()
	if m.gbFocus == 0 {
		m.gbName.Focus()
	} else {
		m.gbMsg.Focus()
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.initViewport()
		return m, nil

	case introTickMsg:
		if m.introTick < len(m.profile.Tagline) {
			m.introTick += 3
			if m.introTick > len(m.profile.Tagline) {
				m.introTick = len(m.profile.Tagline)
			}
			m.syncViewportContent()
			return m, tea.Tick(28*time.Millisecond, func(time.Time) tea.Msg { return introTickMsg{} })
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		if m.githubLoading || m.chatStreaming || m.hireSubmitting {
			m.syncViewportContent()
		}
		return m, cmd

	case githubLoadedMsg:
		m.githubLoading = false
		m.githubStats = services.GitHubStats(msg)
		m.syncViewportContent()
		return m, nil

	case guestbookLoadedMsg:
		if msg.err == nil {
			m.guestbook = msg.entries
		}
		m.syncViewportContent()
		return m, nil

	case chatChunkMsg:
		if msg.chunk.Err != nil {
			m.chatStreaming = false
			m.chatErr = msg.chunk.Err.Error()
			m.syncViewportContent()
			return m, nil
		}
		if msg.chunk.Text != "" {
			m.chatStreamBuf += msg.chunk.Text
		}
		if msg.chunk.Done {
			m.chatStreaming = false
			if strings.TrimSpace(m.chatStreamBuf) != "" {
				m.chatHistory = append(m.chatHistory, services.ChatMessage{
					Role: "model",
					Text: strings.TrimSpace(m.chatStreamBuf),
				})
			}
			m.chatStreamBuf = ""
			m.syncViewportContent()
			m.viewport.GotoBottom()
			return m, nil
		}
		m.syncViewportContent()
		m.viewport.GotoBottom()
		return m, waitForChatChunk(msg.ch)

	case hireResultMsg:
		m.hireSubmitting = false
		if msg.err != nil {
			m.hireErr = msg.err.Error()
		} else {
			if msg.notifiedLive {
				m.hireSuccess = "Inquiry sent! Aliasgar was just notified in real-time."
			} else {
				m.hireSuccess = "Inquiry saved! Aliasgar will get back to you shortly."
			}
			m.hireName.SetValue("")
			m.hireEmail.SetValue("")
			m.hireBudget.SetValue("")
			m.hireBrief.SetValue("")
			m.hireFocus = 0
			m.focusHireField()
		}
		m.syncViewportContent()
		return m, nil

	case snakeTickMsg:
		if m.showSnake {
			m.snake.step()
			return m, snakeTickCmd()
		}
		return m, nil

	case tea.MouseMsg:
		// Click on top tab bar (row 1)
		if msg.Action == tea.MouseActionPress && msg.Y <= 2 && !m.showQR && !m.showSnake {
			x := msg.X
			cursor := 1
			for i, name := range tabNames {
				w := len(name) + 3
				if x >= cursor && x < cursor+w {
					m.switchTab(tabID(i))
					return m, nil
				}
				cursor += w
			}
		}
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd

	case tea.KeyMsg:
		key := msg.String()

		// Always allow Ctrl+C to quit
		if key == "ctrl+c" {
			if m.chatCancel != nil {
				m.chatCancel()
			}
			return m, tea.Quit
		}

		// QR Modal active
		if m.showQR {
			switch key {
			case "esc", "q":
				m.showQR = false
			case " ":
				m.qrShowBooking = !m.qrShowBooking
			}
			return m, nil
		}

		// Snake Easter Egg active
		if m.showSnake {
			switch key {
			case "esc", "q":
				m.showSnake = false
			case "r":
				m.snake.reset()
			case "up", "w":
				m.snake.setDir(point{0, -1})
			case "down", "s":
				m.snake.setDir(point{0, 1})
			case "left", "a":
				m.snake.setDir(point{-1, 0})
			case "right", "d":
				m.snake.setDir(point{1, 0})
			}
			return m, nil
		}

		// Handle active typing modes first
		if m.isTyping() {
			if key == "esc" {
				m.blurAllInputs()
				m.syncViewportContent()
				return m, nil
			}
			switch m.activeTab {
			case tabChat:
				return m.updateChatKeys(msg)
			case tabHire:
				return m.updateHireKeys(msg)
			case tabGuestbook:
				return m.updateGuestbookKeys(msg)
			}
		}

		// Global navigation shortcuts (when not typing in a text input)
		switch key {
		case "1":
			m.switchTab(tabOverview)
			return m, nil
		case "2":
			m.switchTab(tabProjects)
			return m, nil
		case "3":
			m.switchTab(tabExperience)
			return m, nil
		case "4":
			m.switchTab(tabSkills)
			return m, nil
		case "5":
			m.switchTab(tabChat)
			return m, nil
		case "6":
			m.switchTab(tabHire)
			return m, nil
		case "7":
			m.switchTab(tabGuestbook)
			return m, nil
		case "left", "h":
			m.switchTab(m.activeTab - 1)
			return m, nil
		case "right", "l":
			m.switchTab(m.activeTab + 1)
			return m, nil
		case "t":
			m.themeIdx = (m.themeIdx + 1) % len(Themes)
			m.styles = NewStyles(m.renderer, Themes[m.themeIdx])
			m.spinner.Style = m.styles.R.NewStyle().Foreground(m.styles.Theme.Primary)
			m.syncViewportContent()
			return m, nil
		case "q":
			m.showQR = true
			return m, nil
		case "g":
			m.showSnake = true
			m.snake.reset()
			return m, snakeTickCmd()
		}

		// Tab-specific shortcuts when not typing
		switch m.activeTab {
		case tabProjects:
			switch key {
			case "up", "k":
				if m.projectIdx > 0 {
					m.projectIdx--
					m.syncViewportContent()
				}
				return m, nil
			case "down", "j":
				if m.projectIdx < len(m.profile.Projects)-1 {
					m.projectIdx++
					m.syncViewportContent()
				}
				return m, nil
			}
		case tabExperience:
			switch key {
			case "up", "k":
				if m.expIdx > 0 {
					m.expIdx--
					m.syncViewportContent()
				}
				return m, nil
			case "down", "j":
				if m.expIdx < len(m.profile.Experience)-1 {
					m.expIdx++
					m.syncViewportContent()
				}
				return m, nil
			}
		case tabSkills:
			if key == "r" {
				m.githubLoading = true
				m.syncViewportContent()
				return m, m.fetchGitHubCmd()
			}
		case tabChat:
			if key == "i" || key == "enter" {
				m.chatInput.Focus()
				m.syncViewportContent()
				return m, nil
			}
			if key == "ctrl+f" {
				m.projectFitMode = !m.projectFitMode
				m.syncViewportContent()
				return m, nil
			}
		case tabHire:
			if key == "i" || key == "enter" {
				m.hireEditing = true
				m.focusHireField()
				m.syncViewportContent()
				return m, nil
			}
		case tabGuestbook:
			if key == "i" || key == "enter" {
				m.gbEditing = true
				m.focusGuestbookField()
				m.syncViewportContent()
				return m, nil
			}
		}

		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) updateChatKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "ctrl+f":
		m.projectFitMode = !m.projectFitMode
		m.syncViewportContent()
		return m, nil
	case "ctrl+l":
		m.chatHistory = nil
		m.chatStreamBuf = ""
		m.chatErr = ""
		m.syncViewportContent()
		return m, nil
	case "alt+1":
		if m.projectFitMode {
			return m.sendChatPrompt("We need a LangGraph + FastAPI AI agent pipeline for our SaaS.")
		}
		return m.sendChatPrompt("Tell me about Aliasgar's AI and agentic workflow projects.")
	case "alt+2":
		if m.projectFitMode {
			return m.sendChatPrompt("Looking for a Data Engineer to build a Databricks + dbt Lakehouse.")
		}
		return m.sendChatPrompt("What is his Jaslok Hospital research about?")
	case "alt+3":
		if m.projectFitMode {
			return m.sendChatPrompt("Can Aliasgar build a full-stack Next.js + PostgreSQL MVP in 4 weeks?")
		}
		return m.sendChatPrompt("How can I hire Aliasgar or book a call?")
	case "enter":
		prompt := strings.TrimSpace(m.chatInput.Value())
		if prompt == "" || m.chatStreaming {
			return m, nil
		}
		m.chatInput.SetValue("")
		return m.sendChatPrompt(prompt)
	}

	var cmd tea.Cmd
	m.chatInput, cmd = m.chatInput.Update(msg)
	m.syncViewportContent()
	return m, cmd
}

func (m *Model) sendChatPrompt(prompt string) (tea.Model, tea.Cmd) {
	if m.chatStreaming {
		return m, nil
	}
	m.chatErr = ""
	m.chatHistory = append(m.chatHistory, services.ChatMessage{Role: "user", Text: prompt})
	m.chatStreaming = true
	m.chatStreamBuf = ""
	m.syncViewportContent()
	m.viewport.GotoBottom()

	if m.chatCancel != nil {
		m.chatCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 55*time.Second)
	m.chatCancel = cancel

	sysPrompt := m.profile.BuildSystemPrompt(m.projectFitMode)
	historyCopy := append([]services.ChatMessage(nil), m.chatHistory...)
	ch := m.gemini.StreamChat(ctx, sysPrompt, historyCopy)
	return m, waitForChatChunk(ch)
}

func waitForChatChunk(ch <-chan services.StreamChunk) tea.Cmd {
	return func() tea.Msg {
		chunk, ok := <-ch
		if !ok {
			return chatChunkMsg{chunk: services.StreamChunk{Done: true}, ch: ch}
		}
		return chatChunkMsg{chunk: chunk, ch: ch}
	}
}

func (m *Model) updateHireKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "tab":
		m.hireFocus = (m.hireFocus + 1) % 5
		m.focusHireField()
		m.syncViewportContent()
		return m, nil
	case "shift+tab":
		m.hireFocus = (m.hireFocus + 4) % 5
		m.focusHireField()
		m.syncViewportContent()
		return m, nil
	case "ctrl+s":
		return m.submitHireForm()
	case "enter":
		if m.hireFocus == 4 {
			return m.submitHireForm()
		}
		if m.hireFocus < 3 {
			m.hireFocus++
			m.focusHireField()
			m.syncViewportContent()
			return m, nil
		}
	}

	var cmd tea.Cmd
	switch m.hireFocus {
	case 0:
		m.hireName, cmd = m.hireName.Update(msg)
	case 1:
		m.hireEmail, cmd = m.hireEmail.Update(msg)
	case 2:
		m.hireBudget, cmd = m.hireBudget.Update(msg)
	case 3:
		m.hireBrief, cmd = m.hireBrief.Update(msg)
	}
	m.syncViewportContent()
	return m, cmd
}

func (m *Model) submitHireForm() (tea.Model, tea.Cmd) {
	if m.hireSubmitting {
		return m, nil
	}
	name := strings.TrimSpace(m.hireName.Value())
	email := strings.TrimSpace(m.hireEmail.Value())
	budget := strings.TrimSpace(m.hireBudget.Value())
	brief := strings.TrimSpace(m.hireBrief.Value())

	m.hireErr = ""
	m.hireSuccess = ""
	if name == "" || email == "" || brief == "" {
		m.hireErr = "Please fill in your Name, Email, and Project Brief."
		m.syncViewportContent()
		return m, nil
	}

	m.hireSubmitting = true
	m.syncViewportContent()

	return m, func() tea.Msg {
		if m.store != nil {
			if err := m.store.SaveInquiry(name, email, budget, brief); err != nil {
				return hireResultMsg{err: fmt.Errorf("failed to save inquiry: %w", err)}
			}
		}
		notified := false
		if m.notifier != nil && m.notifier.HasWebhook() {
			if err := m.notifier.NotifyInquiry(name, email, budget, brief); err == nil {
				notified = true
			}
		}
		return hireResultMsg{notifiedLive: notified}
	}
}

func (m *Model) updateGuestbookKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "tab", "shift+tab":
		m.gbFocus = (m.gbFocus + 1) % 2
		m.focusGuestbookField()
		m.syncViewportContent()
		return m, nil
	case "enter":
		if m.gbFocus == 0 {
			m.gbFocus = 1
			m.focusGuestbookField()
			m.syncViewportContent()
			return m, nil
		}
		author := strings.TrimSpace(m.gbName.Value())
		note := strings.TrimSpace(m.gbMsg.Value())
		m.gbErr = ""
		m.gbStatus = ""
		if note == "" {
			m.gbErr = "Please write a short note before signing."
			m.syncViewportContent()
			return m, nil
		}
		if m.store != nil {
			if err := m.store.AddGuestbookEntry(author, note); err != nil {
				m.gbErr = err.Error()
				m.syncViewportContent()
				return m, nil
			}
		}
		m.gbMsg.SetValue("")
		m.gbStatus = "Thanks for signing the guestbook!"
		return m, m.loadGuestbookCmd()
	}

	var cmd tea.Cmd
	if m.gbFocus == 0 {
		m.gbName, cmd = m.gbName.Update(msg)
	} else {
		m.gbMsg, cmd = m.gbMsg.Update(msg)
	}
	m.syncViewportContent()
	return m, cmd
}

func (m *Model) syncViewportContent() {
	if !m.vpReady {
		return
	}
	w := m.viewport.Width
	var content string
	switch m.activeTab {
	case tabOverview:
		content = m.renderOverview(w)
	case tabProjects:
		content = m.renderProjects(w)
	case tabExperience:
		content = m.renderExperience(w)
	case tabSkills:
		content = m.renderSkillsAndGitHub(w)
	case tabChat:
		content = m.renderChat(w)
	case tabHire:
		content = m.renderHireMe(w)
	case tabGuestbook:
		content = m.renderGuestbook(w)
	}
	m.viewport.SetContent(content)
}

func (m *Model) View() string {
	s := m.styles

	if m.showQR {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, m.renderQRModal())
	}
	if m.showSnake {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, m.snake.render(s))
	}

	// Top tab bar
	var tabs []string
	for i, name := range tabNames {
		if tabID(i) == m.activeTab {
			tabs = append(tabs, s.TabActive.Render(name))
		} else {
			tabs = append(tabs, s.TabInactive.Render(name))
		}
	}
	tabRow := strings.Join(tabs, " ")
	divider := s.R.NewStyle().Foreground(s.Theme.Border).Render(strings.Repeat("─", maxInt(20, m.width-2)))

	// Footer status bar
	modeInfo := s.Muted.Render("Theme: ") + s.KeyHint.Render(Themes[m.themeIdx].Name)
	hints := fmt.Sprintf(
		"%s tabs  •  %s theme  •  %s QR  •  %s snake  •  %s quit",
		s.KeyHint.Render("1-7 / ←→"),
		s.KeyHint.Render("t"),
		s.KeyHint.Render("q"),
		s.KeyHint.Render("g"),
		s.KeyHint.Render("Ctrl+C"),
	)
	if m.isTyping() {
		hints = s.BadgeAccent.Render("TYPING MODE") + "  " + s.KeyHint.Render("Esc") + s.Muted.Render(" to exit input & switch tabs")
	}
	footer := s.Footer.Render(hints + "   |   " + modeInfo)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		" "+tabRow,
		" "+divider,
		" "+m.viewport.View(),
		" "+divider,
		footer,
	)
}
