package data

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Education struct {
	Institution string `json:"institution"`
	Degree      string `json:"degree"`
	Period      string `json:"period"`
	CGPA        string `json:"cgpa"`
}

type Project struct {
	Name       string   `json:"name"`
	Subtitle   string   `json:"subtitle"`
	Summary    string   `json:"summary"`
	Highlights []string `json:"highlights"`
	Tech       []string `json:"tech"`
	LiveURL    string   `json:"live_url"`
	RepoURL    string   `json:"repo_url"`
}

type Experience struct {
	Role         string   `json:"role"`
	Organization string   `json:"organization"`
	Period       string   `json:"period"`
	Location     string   `json:"location"`
	Type         string   `json:"type"`
	Bullets      []string `json:"bullets"`
}

type SkillGroup struct {
	Category string   `json:"category"`
	Items    []string `json:"items"`
}

type Profile struct {
	Name           string       `json:"name"`
	Handle         string       `json:"handle"`
	Tagline        string       `json:"tagline"`
	Location       string       `json:"location"`
	Timezone       string       `json:"timezone"`
	Availability   string       `json:"availability"`
	Email          string       `json:"email"`
	PersonalEmail  string       `json:"personal_email"`
	Phone          string       `json:"phone"`
	Website        string       `json:"website"`
	BookingURL     string       `json:"booking_url"`
	GitHubUsername string       `json:"github_username"`
	GitHubURL      string       `json:"github_url"`
	LinkedInURL    string       `json:"linkedin_url"`
	Education      Education    `json:"education"`
	Highlights     []string     `json:"highlights"`
	Projects       []Project    `json:"projects"`
	Experience     []Experience `json:"experience"`
	Skills         []SkillGroup `json:"skills"`
}

func LoadProfile(path string) (*Profile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read profile %s: %w", path, err)
	}
	var p Profile
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("parse profile %s: %w", path, err)
	}
	return &p, nil
}

// BuildSystemPrompt builds a rich context prompt for the Gemini AI assistant.
func (p *Profile) BuildSystemPrompt(projectFitMode bool) string {
	var b strings.Builder

	if projectFitMode {
		b.WriteString(fmt.Sprintf(`You are %s's Client Solutions & Project-Fit Advisor inside an interactive SSH terminal portfolio.
Your job: When a potential client describes a project, idea, or hiring need, evaluate how %s's exact skills, past projects, and experience make him a strong fit.
Format your response cleanly in plain text (no markdown headers or bold asterisks, use simple dashes and short paragraphs suitable for a terminal):
1. Fit Verdict (Strong Fit / Great Fit / Partial Fit) and why in 1-2 sentences.
2. Most Relevant Past Work (cite 1-2 of %s's actual projects/roles).
3. Suggested Tech Approach & Stack %s would use.
4. Clear next step: invite them to switch to the [Hire Me] tab (press 6) or visit %s to book a call.
Stay honest—never invent skills or projects not listed below. Keep answers concise (under 180 words).
`, p.Name, p.Name, p.Name, p.Name, p.BookingURL))
	} else {
		b.WriteString(fmt.Sprintf(`You are %s's official AI assistant inside his interactive SSH terminal portfolio (imalibtw.in).
Only answer questions about %s, his engineering skills, projects, research, experience, education, availability, and how to hire/contact him.
If asked about unrelated topics, politely steer back to %s. Never fabricate facts.
Keep responses crisp, friendly, and plain-text formatted (no markdown ** or ##) so they look clean in a terminal. Aim for 3-6 concise lines unless asked for detail.
`, p.Name, p.Name, p.Name))
	}

	b.WriteString("\n--- PROFILE DATA ---\n")
	b.WriteString(fmt.Sprintf("Name: %s (%s)\n", p.Name, p.Handle))
	b.WriteString(fmt.Sprintf("Tagline: %s\n", p.Tagline))
	b.WriteString(fmt.Sprintf("Location: %s | Availability: %s\n", p.Location, p.Availability))
	b.WriteString(fmt.Sprintf("Education: %s at %s (%s, CGPA %s)\n", p.Education.Degree, p.Education.Institution, p.Education.Period, p.Education.CGPA))
	b.WriteString(fmt.Sprintf("Links: Website=%s | Booking=%s | GitHub=%s | LinkedIn=%s | Email=%s\n", p.Website, p.BookingURL, p.GitHubURL, p.LinkedInURL, p.Email))

	b.WriteString("\nExperience:\n")
	for _, e := range p.Experience {
		b.WriteString(fmt.Sprintf("- %s at %s (%s): %s\n", e.Role, e.Organization, e.Period, strings.Join(e.Bullets, " ")))
	}

	b.WriteString("\nProjects:\n")
	for _, pr := range p.Projects {
		b.WriteString(fmt.Sprintf("- %s (%s) [%s]: %s\n", pr.Name, pr.Subtitle, strings.Join(pr.Tech, ", "), pr.Summary))
	}

	b.WriteString("\nSkills:\n")
	for _, sg := range p.Skills {
		b.WriteString(fmt.Sprintf("- %s: %s\n", sg.Category, strings.Join(sg.Items, ", ")))
	}

	return b.String()
}
