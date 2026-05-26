package handlers

import (
	"io"
	"log"
	"net/http"
	"strings"

	"dep-risk-scanner/ai"
	"dep-risk-scanner/osv"
	"dep-risk-scanner/parser"

	"github.com/gin-gonic/gin"
)

// ScanResponse is what we return to the frontend
type ScanResponse struct {
    Deps      []osv.DepResult `json:"deps"`
    AISummary ai.AISummary    `json:"aiSummary"`
}

// Scan is the handler function for POST /scan
// *gin.Context is Gin's equivalent of (req, res) in Express.js
func Scan(c *gin.Context) {
    // Read the uploaded file
    // c.Request.FormFile works like multer in Node — gets the file from multipart form
    file, header, err := c.Request.FormFile("file")
    if err != nil {
        // c.JSON is like res.json() in Express
        c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
        return // in Go, you return early to stop execution (no else needed)
    }
    defer file.Close()

    // Read all the file bytes into memory
    fileBytes, err := io.ReadAll(file)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read file"})
        return
    }

    content := string(fileBytes) // convert bytes to string

    // Detect file type by name and parse accordingly
    var deps []parser.Dependency
    filename := strings.ToLower(header.Filename)

    if strings.Contains(filename, "package.json") {
        deps, err = parser.ParsePackageJSON(content)
    } else if strings.Contains(filename, "go.mod") {
        deps, err = parser.ParseGoMod(content)
    } else {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Only package.json and go.mod are supported"})
        return
    }

    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse file: " + err.Error()})
        return
    }

    if len(deps) == 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "No dependencies found in file"})
        return
    }

    // Fetch vulnerability data for all deps concurrently
    results := osv.FetchAll(deps)

    // Ask Claude for a summary
    summary, err := ai.Summarize(results)
    if err != nil {
        // Log the error for debugging and return a safe fallback
        log.Printf("ai.Summarize failed: %v", err)
        summary = ai.AISummary{
            OverallRisk:     "UNKNOWN",
            Recommendations: []string{"AI summary unavailable"},
        }
    }

    // Return everything to the frontend
    c.JSON(http.StatusOK, ScanResponse{
        Deps:      results,
        AISummary: summary,
    })
}