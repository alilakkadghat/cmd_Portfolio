package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Notifier struct {
	webhookURL     string
	telegramToken  string
	telegramChatID string
	client         *http.Client
}

func NewNotifier(webhookURL, telegramToken, telegramChatID string) *Notifier {
	return &Notifier{
		webhookURL:     strings.TrimSpace(webhookURL),
		telegramToken:  strings.TrimSpace(telegramToken),
		telegramChatID: strings.TrimSpace(telegramChatID),
		client:         &http.Client{Timeout: 8 * time.Second},
	}
}

func (n *Notifier) HasWebhook() bool {
	return n.webhookURL != "" || (n.telegramToken != "" && n.telegramChatID != "")
}

func (n *Notifier) NotifyInquiry(name, email, budget, message string) error {
	var firstErr error

	if n.webhookURL != "" {
		if err := n.sendWebhook(name, email, budget, message); err != nil {
			firstErr = err
		}
	}

	if n.telegramToken != "" && n.telegramChatID != "" {
		if err := n.sendTelegram(name, email, budget, message); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	return firstErr
}

func (n *Notifier) sendWebhook(name, email, budget, message string) error {
	if budget == "" {
		budget = "Not specified"
	}

	var payload any
	switch {
	case strings.Contains(n.webhookURL, "discord.com/api/webhooks") || strings.Contains(n.webhookURL, "discordapp.com/api/webhooks"):
		payload = map[string]any{
			"username": "imalibtw.in SSH Portfolio",
			"embeds": []map[string]any{
				{
					"title":       "New Client Inquiry via SSH Terminal",
					"color":       0x00E5FF,
					"description": message,
					"fields": []map[string]any{
						{"name": "Name", "value": name, "inline": true},
						{"name": "Email", "value": email, "inline": true},
						{"name": "Budget / Scope", "value": budget, "inline": true},
					},
					"timestamp": time.Now().UTC().Format(time.RFC3339),
				},
			},
		}
	case strings.Contains(n.webhookURL, "hooks.slack.com"):
		payload = map[string]any{
			"text": fmt.Sprintf("*New SSH Portfolio Inquiry*\n*Name:* %s\n*Email:* %s\n*Budget:* %s\n*Message:* %s", name, email, budget, message),
		}
	default:
		payload = map[string]any{
			"source":    "imalibtw-ssh-portfolio",
			"name":      name,
			"email":     email,
			"budget":    budget,
			"message":   message,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		}
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := n.client.Post(n.webhookURL, "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}
	return nil
}

func (n *Notifier) sendTelegram(name, email, budget, message string) error {
	if budget == "" {
		budget = "Not specified"
	}
	text := fmt.Sprintf(
		"New SSH Portfolio Inquiry\n\nName: %s\nEmail: %s\nBudget: %s\n\nMessage:\n%s",
		name, email, budget, message,
	)
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", n.telegramToken)
	body, _ := json.Marshal(map[string]string{
		"chat_id": n.telegramChatID,
		"text":    text,
	})
	resp, err := n.client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("telegram returned status %d", resp.StatusCode)
	}
	return nil
}
