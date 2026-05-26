package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"

	"dep-risk-scanner/osv"
)

type AISummary struct {
	OverallRisk     string   `json:"overallRisk"`
	Recommendations []string `json:"recommendations"`
}

// Gemini Request Structures
type GeminiRequest struct {
	Contents []Content `json:"contents"`
}

type Content struct {
	Parts []Part `json:"parts"`
}

type Part struct {
	Text string `json:"text"`
}

// Gemini Response Structures
type GeminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func Summarize(results []osv.DepResult) (AISummary, error) {
	prompt := buildPrompt(results)

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return AISummary{}, fmt.Errorf("GEMINI_API_KEY not set")
	}

	// 1. Sanitize the model name (removes any accidental spaces or newlines)
	model := strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
	if model == "" {
		model = "gemini-1.5-flash"
	}

	reqBody := GeminiRequest{
		Contents: []Content{
			{
				Parts: []Part{
					{Text: prompt},
				},
			},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return AISummary{}, err
	}

	// 2. USE v1beta INSTEAD OF v1
	// This is the most common fix for the 404 error with 1.5 models
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, apiKey)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return AISummary{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return AISummary{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var b bytes.Buffer
		_, _ = b.ReadFrom(resp.Body)
		return AISummary{}, fmt.Errorf("Gemini API error (%d): %s", resp.StatusCode, b.String())
	}

	var geminiResp GeminiResponse
	err = json.NewDecoder(resp.Body).Decode(&geminiResp)
	if err != nil {
		return AISummary{}, err
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return AISummary{}, fmt.Errorf("empty response from Gemini")
	}

	return parseAIResponse(geminiResp.Candidates[0].Content.Parts[0].Text), nil
}

func buildPrompt(results []osv.DepResult) string {
	var sb strings.Builder
	sb.WriteString("You are a security expert. Analyze this dependency scan and provide a concise summary.\n\n")

	vulnerableDeps := make([]osv.DepResult, 0)
	severityCounts := map[string]int{"CRITICAL": 0, "HIGH": 0, "MEDIUM": 0, "LOW": 0}
	totalVulns := 0

	for _, dep := range results {
		if len(dep.Vulns) > 0 {
			vulnerableDeps = append(vulnerableDeps, dep)
			totalVulns += len(dep.Vulns)
			for _, vuln := range dep.Vulns {
				severity := strings.ToUpper(strings.TrimSpace(vuln.Severity))
				if _, ok := severityCounts[severity]; ok {
					severityCounts[severity]++
				}
			}
		}
	}

	if len(vulnerableDeps) == 0 {
		sb.WriteString("No vulnerabilities found.\n")
	} else {
		sort.Slice(vulnerableDeps, func(i, j int) bool {
			return severityRank(vulnerableDeps[i].WorstSeverity) < severityRank(vulnerableDeps[j].WorstSeverity)
		})

		sb.WriteString(fmt.Sprintf("Total vulnerable packages: %d\n", len(vulnerableDeps)))
		sb.WriteString(fmt.Sprintf("Total vulnerabilities: %d\n", totalVulns))
		sb.WriteString(fmt.Sprintf("Severity counts: CRITICAL=%d, HIGH=%d, MEDIUM=%d, LOW=%d\n\n", severityCounts["CRITICAL"], severityCounts["HIGH"], severityCounts["MEDIUM"], severityCounts["LOW"]))

		limit := 10
		if len(vulnerableDeps) < limit {
			limit = len(vulnerableDeps)
		}

		sb.WriteString("Top vulnerable packages:\n")
		for i := 0; i < limit; i++ {
			dep := vulnerableDeps[i]
			sb.WriteString(fmt.Sprintf("- %s@%s (Severity: %s, Vulns: %d)\n", dep.Name, dep.Version, dep.WorstSeverity, len(dep.Vulns)))
			for j, vuln := range dep.Vulns {
				if j >= 3 {
					sb.WriteString("  - ...\n")
					break
				}
				summary := trimForPrompt(vuln.Summary, 140)
				sb.WriteString(fmt.Sprintf("  - %s: %s\n", vuln.ID, summary))
			}
		}
	}

	sb.WriteString("\nRespond ONLY with a JSON object. Do not include markdown formatting or explanations:\n")
	sb.WriteString(`{"overallRisk": "CRITICAL|HIGH|MEDIUM|LOW|NONE", "recommendations": ["string"]}`)

	return sb.String()
}

func parseAIResponse(text string) AISummary {
	// Remove markdown code blocks if the AI adds them (e.g., ```json ... ```)
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)

	var summary AISummary
	err := json.Unmarshal([]byte(text), &summary)
	if err != nil {
		return AISummary{
			OverallRisk:     "UNKNOWN",
			Recommendations: []string{"Failed to parse AI response: " + err.Error()},
		}
	}
	return summary
}

func severityRank(severity string) int {
	switch strings.ToUpper(strings.TrimSpace(severity)) {
	case "CRITICAL":
		return 0
	case "HIGH":
		return 1
	case "MEDIUM":
		return 2
	case "LOW":
		return 3
	default:
		return 4
	}
}

func trimForPrompt(text string, maxLen int) string {
	text = strings.TrimSpace(text)
	if len(text) <= maxLen {
		return text
	}

	return text[:maxLen-3] + "..."
}