package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type GitHubRepo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Language    string `json:"language"`
	Stars       int    `json:"stargazers_count"`
	HTMLURL     string `json:"html_url"`
	UpdatedAt   string `json:"updated_at"`
}

type GitHubEvent struct {
	Type      string
	Repo      string
	Summary   string
	CreatedAt time.Time
}

type GitHubStats struct {
	Username          string
	PublicRepos       int
	Followers         int
	Following         int
	TotalContribsYear int
	ContribLevels     []int // last 140 days (20 weeks x 7 days), levels 0..4
	TopRepos          []GitHubRepo
	RecentEvents      []GitHubEvent
	FetchedAt         time.Time
	Err               error
}

type GitHubService struct {
	username string
	token    string
	client   *http.Client

	mu        sync.RWMutex
	cache     *GitHubStats
	expiresAt time.Time
}

func NewGitHubService(username, token string) *GitHubService {
	return &GitHubService{
		username: username,
		token:    token,
		client:   &http.Client{Timeout: 8 * time.Second},
	}
}

func (g *GitHubService) GetStats() GitHubStats {
	g.mu.RLock()
	if g.cache != nil && time.Now().Before(g.expiresAt) {
		cached := *g.cache
		g.mu.RUnlock()
		return cached
	}
	g.mu.RUnlock()

	stats := g.fetchFresh()

	g.mu.Lock()
	g.cache = &stats
	if stats.Err == nil {
		g.expiresAt = time.Now().Add(15 * time.Minute)
	} else {
		g.expiresAt = time.Now().Add(2 * time.Minute)
	}
	g.mu.Unlock()

	return stats
}

func (g *GitHubService) fetchFresh() GitHubStats {
	stats := GitHubStats{
		Username:  g.username,
		FetchedAt: time.Now(),
	}

	// 1. User profile
	var user struct {
		PublicRepos int `json:"public_repos"`
		Followers   int `json:"followers"`
		Following   int `json:"following"`
	}
	if err := g.getJSON(fmt.Sprintf("https://api.github.com/users/%s", g.username), &user); err != nil {
		stats.Err = err
		return stats
	}
	stats.PublicRepos = user.PublicRepos
	stats.Followers = user.Followers
	stats.Following = user.Following

	// 2. Recent repos
	var repos []GitHubRepo
	if err := g.getJSON(fmt.Sprintf("https://api.github.com/users/%s/repos?sort=updated&per_page=6", g.username), &repos); err == nil {
		stats.TopRepos = repos
	}

	// 3. Recent public events
	var rawEvents []struct {
		Type string `json:"type"`
		Repo struct {
			Name string `json:"name"`
		} `json:"repo"`
		Payload struct {
			Size   int    `json:"size"`
			Action string `json:"action"`
		} `json:"payload"`
		CreatedAt time.Time `json:"created_at"`
	}
	if err := g.getJSON(fmt.Sprintf("https://api.github.com/users/%s/events/public?per_page=8", g.username), &rawEvents); err == nil {
		for _, ev := range rawEvents {
			summary := ev.Type
			switch ev.Type {
			case "PushEvent":
				commits := ev.Payload.Size
				if commits <= 0 {
					commits = 1
				}
				summary = fmt.Sprintf("Pushed %d commit(s)", commits)
			case "CreateEvent":
				summary = "Created branch/repo"
			case "PullRequestEvent":
				summary = fmt.Sprintf("PR %s", ev.Payload.Action)
			case "WatchEvent":
				summary = "Starred repo"
			}
			stats.RecentEvents = append(stats.RecentEvents, GitHubEvent{
				Type:      ev.Type,
				Repo:      ev.Repo.Name,
				Summary:   summary,
				CreatedAt: ev.CreatedAt,
			})
			if len(stats.RecentEvents) >= 5 {
				break
			}
		}
	}

	// 4. Contribution graph (public contributions API)
	var contribResp struct {
		Total map[string]int `json:"total"`
		Contribs []struct {
			Date  string `json:"date"`
			Count int    `json:"count"`
			Level int    `json:"level"`
		} `json:"contributions"`
	}
	if err := g.getJSON(fmt.Sprintf("https://github-contributions-api.jogruber.de/v4/%s?y=last", g.username), &contribResp); err == nil {
		for _, v := range contribResp.Total {
			stats.TotalContribsYear += v
		}
		n := len(contribResp.Contribs)
		const window = 140 // 20 weeks x 7 days
		start := 0
		if n > window {
			start = n - window
		}
		levels := make([]int, 0, window)
		for i := start; i < n; i++ {
			levels = append(levels, contribResp.Contribs[i].Level)
		}
		stats.ContribLevels = levels
	}

	return stats
}

func (g *GitHubService) getJSON(url string, target any) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "imalibtw-ssh-portfolio")
	req.Header.Set("Accept", "application/vnd.github+json")
	if g.token != "" && (len(url) >= 22 && url[:22] == "https://api.github.com") {
		req.Header.Set("Authorization", "Bearer "+g.token)
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}
