package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/alilakkadghat/terminal-portfolio/internal/config"
	"github.com/alilakkadghat/terminal-portfolio/internal/data"
	"github.com/alilakkadghat/terminal-portfolio/internal/services"
	"github.com/alilakkadghat/terminal-portfolio/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/activeterm"
	wishbubbletea "github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
)

func main() {
	cfg := config.Load()

	profile, err := data.LoadProfile(cfg.ProfilePath)
	if err != nil {
		log.Fatalf("Failed to load profile: %v", err)
	}

	store, err := services.NewStore(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to initialize SQLite store: %v", err)
	}
	defer store.Close()

	gemini := services.NewGeminiService(cfg.GeminiAPIKey, cfg.GeminiModel)
	github := services.NewGitHubService(profile.GitHubUsername, cfg.GitHubToken)
	notifier := services.NewNotifier(cfg.WebhookURL, cfg.TelegramBotTok, cfg.TelegramChatID)

	if dir := filepath.Dir(cfg.HostKeyPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			log.Fatalf("Failed to create host key dir: %v", err)
		}
	}

	teaHandler := func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
		pty, _, _ := s.Pty()
		renderer := wishbubbletea.MakeRenderer(s)
		model := tui.NewModel(
			renderer,
			profile,
			store,
			gemini,
			github,
			notifier,
			pty.Window.Width,
			pty.Window.Height,
		)
		return model, []tea.ProgramOption{
			tea.WithAltScreen(),
			tea.WithMouseCellMotion(),
		}
	}

	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	srv, err := wish.NewServer(
		wish.WithAddress(addr),
		wish.WithHostKeyPath(cfg.HostKeyPath),
		wish.WithMiddleware(
			wishbubbletea.Middleware(teaHandler),
			activeterm.Middleware(),
			logging.Middleware(),
		),
	)
	if err != nil {
		log.Fatalf("Could not create SSH server: %v", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("Starting imalibtw.in SSH Portfolio Server on %s", addr)
	log.Printf("Connect with: ssh -p %d localhost", cfg.Port)
	if !gemini.IsConfigured() {
		log.Printf("Note: GEMINI_API_KEY not set — AI Chat running in offline preview mode")
	}
	if !notifier.HasWebhook() {
		log.Printf("Note: WEBHOOK_URL / TELEGRAM_* not set — Hire Me inquiries will still save to SQLite (%s)", cfg.DBPath)
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Fatalf("SSH server error: %v", err)
		}
	}()

	<-done
	log.Println("Shutting down SSH server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Printf("Graceful shutdown error: %v", err)
	}
	fmt.Println("Goodbye.")
}
