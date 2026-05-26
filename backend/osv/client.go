package osv

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"dep-risk-scanner/parser"
)

type osvQueryRequest struct {
    Package osvQueryPackage `json:"package"`
    Version string          `json:"version"`
}

type osvQueryPackage struct {
    Name      string `json:"name"`
    Ecosystem string `json:"ecosystem"`
}

type osvQueryResponse struct {
    Vulns []osvVuln `json:"vulns"`
}

type osvVuln struct {
    ID             string              `json:"id"`
    Summary        string              `json:"summary"`
    Details        string              `json:"details"`
    Severity       []osvSeverity       `json:"severity"`
    Affected       []osvAffected       `json:"affected"`
    DatabaseSpecific osvDatabaseSpecific `json:"database_specific"`
}

type osvSeverity struct {
    Type  string `json:"type"`
    Score string `json:"score"`
}

type osvAffected struct {
    Package           osvPackage            `json:"package"`
    Ranges            []osvRange            `json:"ranges"`
    EcosystemSpecific osvEcosystemSpecific   `json:"ecosystem_specific"`
}

type osvPackage struct {
    Name      string `json:"name"`
    Ecosystem string `json:"ecosystem"`
}

type osvRange struct {
    Type   string       `json:"type"`
    Events []osvEvent   `json:"events"`
}

type osvEvent struct {
    Introduced string `json:"introduced"`
    Fixed      string `json:"fixed"`
}

type osvEcosystemSpecific struct {
    Severity string `json:"severity"`
}

type osvDatabaseSpecific struct {
    Severity string `json:"severity"`
}

// OsvVuln is one vulnerability returned to the frontend.
type OsvVuln struct {
    ID                     string `json:"id"`
    Summary                string `json:"summary"`
    Severity               string `json:"severity"`
    PackageName            string `json:"packageName"`
    VulnerableVersionRange string `json:"vulnerableVersionRange"`
}


// DepResult is send back to the frontend for each package
type DepResult struct {
    Name          string    `json:"name"`
    Version       string    `json:"version"`
    Ecosystem     string    `json:"ecosystem"`
    Vulns         []OsvVuln `json:"vulns"`
    WorstSeverity string    `json:"worstSeverity"` 
}

// FetchAll takes all dependencies and fetches CVE data for each one
func FetchAll(deps []parser.Dependency) []DepResult {
    // Make a results slice with the same length as deps
    results := make([]DepResult, len(deps))

    // sync.WaitGroup is Go's way to wait for multiple goroutines to finish
    var wg sync.WaitGroup

    // sync.Mutex prevents two goroutines from writing to the same variable at the same time
    var mu sync.Mutex

    for i, dep := range deps {
        wg.Add(1) 

        go func(index int, d parser.Dependency) {
            defer wg.Done()

            vulns, err := fetchOne(d)
            if err != nil {
                vulns = []OsvVuln{} // on error, just return empty
            }

            result := DepResult{
                Name:          d.Name,
                Version:       d.Version,
                Ecosystem:     d.Ecosystem,
                Vulns:         vulns,
                WorstSeverity: calcWorstSeverity(vulns),
            }

            // Lock before writing to the shared slice
            mu.Lock()
            results[index] = result
            mu.Unlock()

        }(i, dep)
    }

    wg.Wait() // block here until all goroutines call wg.Done()

    return results
}

// fetchOne calls the OSV API for a single dependency
func fetchOne(dep parser.Dependency) ([]OsvVuln, error) {
    reqBody := osvQueryRequest{
        Package: osvQueryPackage{
            Name:      dep.Name,
            Ecosystem: dep.Ecosystem,
        },
        Version: dep.Version,
    }

    bodyBytes, err := json.Marshal(reqBody)
    if err != nil {
        return nil, err
    }

    req, err := http.NewRequest(http.MethodPost, "https://api.osv.dev/v1/query", strings.NewReader(string(bodyBytes)))
    if err != nil {
        return nil, err
    }

    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("OSV returned status %d", resp.StatusCode)
    }

    var queryResp osvQueryResponse
    err = json.NewDecoder(resp.Body).Decode(&queryResp)
    if err != nil {
        return nil, err
    }

    results := make([]OsvVuln, 0)
    for _, vuln := range queryResp.Vulns {
        severity := severityFromVuln(vuln)

        packageName := dep.Name
        vulnerableRange := ""
        if len(vuln.Affected) > 0 {
            packageName = vuln.Affected[0].Package.Name
            vulnerableRange = formatRange(vuln.Affected[0].Ranges)
        }

        results = append(results, OsvVuln{
            ID:                     vuln.ID,
            Summary:                vuln.Summary,
            Severity:               severity,
            PackageName:            packageName,
            VulnerableVersionRange: vulnerableRange,
        })
    }

    return results, nil
}

// calcWorstSeverity looks at all vulns and returns the most severe level
func calcWorstSeverity(vulns []OsvVuln) string {
    if len(vulns) == 0 {
        return "NONE"
    }

    // Order from worst to best
    order := []string{"CRITICAL", "HIGH", "MEDIUM", "LOW"}

    worst := "LOW"
    for _, vuln := range vulns {
        level := normalizeSeverity(vuln.Severity)
        if indexOf(order, level) < indexOf(order, worst) {
            worst = level
        }
    }

    return worst
}

func normalizeEcosystem(ecosystem string) string {
    return strings.TrimSpace(ecosystem)
}

func normalizeSeverity(severity string) string {
    switch strings.ToUpper(strings.TrimSpace(severity)) {
    case "CRITICAL", "HIGH", "MEDIUM", "LOW":
        return strings.ToUpper(strings.TrimSpace(severity))
    default:
        return "LOW"
    }
}

func severityFromVuln(vuln osvVuln) string {
    if severity := severityFromDatabaseSpecific(vuln.DatabaseSpecific); severity != "" {
        return severity
    }

    if severity := severityFromSeverityList(vuln.Severity); severity != "" {
        return severity
    }

    return severityFromAffected(vuln.Affected)
}

func severityFromDatabaseSpecific(databaseSpecific osvDatabaseSpecific) string {
    severity := strings.ToUpper(strings.TrimSpace(databaseSpecific.Severity))
    if severity == "" {
        return ""
    }

    return normalizeSeverity(severity)
}

func severityFromSeverityList(severities []osvSeverity) string {
    for _, sev := range severities {
        score := strings.TrimSpace(sev.Score)
        if score == "" {
            continue
        }

        if parsed := severityFromCVSS(score); parsed != "" {
            return parsed
        }
    }

    return ""
}

func severityFromAffected(affected []osvAffected) string {
    for _, entry := range affected {
        severity := strings.ToUpper(strings.TrimSpace(entry.EcosystemSpecific.Severity))
        if severity != "" {
            return normalizeSeverity(severity)
        }
    }

    return ""
}

func severityFromCVSS(score string) string {
    // OSV often returns CVSS vector strings here; use the leading numeric score if present.
    if strings.HasPrefix(strings.ToUpper(score), "CVSS:") {
        return ""
    }

    switch {
    case strings.Contains(score, "9"):
        return "CRITICAL"
    case strings.Contains(score, "8") || strings.Contains(score, "7"):
        return "HIGH"
    case strings.Contains(score, "6") || strings.Contains(score, "5") || strings.Contains(score, "4"):
        return "MEDIUM"
    case score != "":
        return "LOW"
    default:
        return ""
    }
}

func formatRange(ranges []osvRange) string {
    if len(ranges) == 0 {
        return ""
    }

    parts := make([]string, 0, len(ranges))
    for _, r := range ranges {
        if len(r.Events) == 0 {
            parts = append(parts, r.Type)
            continue
        }

        segments := make([]string, 0, len(r.Events))
        for _, event := range r.Events {
            if event.Introduced != "" {
                segments = append(segments, "introduced "+event.Introduced)
            }
            if event.Fixed != "" {
                segments = append(segments, "fixed "+event.Fixed)
            }
        }

        if len(segments) > 0 {
            parts = append(parts, r.Type+": "+strings.Join(segments, ", "))
        }
    }

    return strings.Join(parts, " | ")
}

// indexOf finds the position of a string in a slice
func indexOf(slice []string, item string) int {
    for i, v := range slice {
        if v == item {
            return i
        }
    }
    return len(slice)
}