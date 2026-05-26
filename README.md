# Dependency Risk Scanner

![Next.js](https://img.shields.io/badge/Next.js-16-black)
![Go](https://img.shields.io/badge/Go-1.25-blue)

Dependency Risk Scanner is a full-stack security project designed to give developers a fast, practical way to inspect dependency risk before release. The app accepts dependency manifests instead of full source code, which keeps scans lightweight and easy to run during normal development workflows. For now, it supports package.json and go.mod, covering two common ecosystems in student and startup projects: JavaScript/TypeScript and Go.

## Features

- Upload package.json or go.mod using drag-and-drop or click-to-browse
- Parse npm and Go dependency files and normalize versions for lookup
- Run concurrent vulnerability queries against OSV.dev for fast scanning
- Generate an AI security summary with overall risk and remediation recommendations
- View color-coded severity cards (Critical, High, Medium, Low/Clean)
- Filter results by severity to prioritize high-risk packages
- Copy fix commands directly from the UI for faster remediation

## Tech Stack

- Frontend - Next.js 16, React 19, TypeScript
- Backend - Go 1.25, Gin, gin-contrib/cors
- AI - Google Gemini API
- Vulnerability Data - OSV.dev API

## Prerequisites

- Node.js 18+
- npm 9+
- Go 1.21+ (project currently uses Go 1.25)
- A Google AI Studio API key for Gemini

## Getting Started

1. Clone the repository

```bash
git clone https://github.com/yourname/dep-risk-scanner.git
cd dep-risk-scanner
```

2. Set up and run the backend

```bash
cd backend
go mod download
```

Create backend/.env with this content:

```env
GEMINI_API_KEY=your_gemini_api_key
GEMINI_MODEL=gemini-2.5-flash
PORT=8080
```

Then start the backend server:

```bash
go run main.go
```

3. Set up and run the frontend

```bash
cd ../frontend
npm install
```

Create frontend/.env.local with this content:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

Then start the frontend server:

```bash
npm run dev
```

4. Open the app

Navigate to http://localhost:3000

## Environment Variables

### Backend (backend/.env)

| Variable       | Required | Description                                   |
| -------------- | -------- | --------------------------------------------- |
| GEMINI_API_KEY | Yes      | API key used to call Google Gemini            |
| GEMINI_MODEL   | No       | Gemini model name (default: gemini-2.5-flash) |
| PORT           | No       | Backend port (default: 8080)                  |

### Frontend (frontend/.env.local)

| Variable            | Required | Description                                           |
| ------------------- | -------- | ----------------------------------------------------- |
| NEXT_PUBLIC_API_URL | Yes      | Backend base URL (for example: http://localhost:8080) |

## Usage

1. Drop a package.json or go.mod file into the upload zone
2. Wait while the app parses dependencies and fetches OSV vulnerability data
3. Review the AI summary banner for overall risk and top recommendations
4. Use the filter bar to focus on Critical, High, Medium, or Clean packages
5. Open dependency cards and copy fix commands to begin remediation

## API Reference

### POST /scan

Scans an uploaded dependency file for vulnerabilities and returns per-package results plus an AI summary.

Request content type: multipart/form-data

| Field | Type | Description                   |
| ----- | ---- | ----------------------------- |
| file  | File | A package.json or go.mod file |

Response: 200 OK

```json
{
  "deps": [
    {
      "name": "lodash",
      "version": "4.17.4",
      "ecosystem": "npm",
      "worstSeverity": "CRITICAL",
      "vulns": [
        {
          "id": "GHSA-xxxx-yyyy-zzzz",
          "summary": "Prototype pollution vulnerability",
          "severity": "HIGH",
          "packageName": "lodash",
          "vulnerableVersionRange": "SEMVER: introduced 0, fixed 4.17.21"
        }
      ]
    }
  ],
  "aiSummary": {
    "overallRisk": "HIGH",
    "recommendations": ["Upgrade lodash to 4.17.21 or newer"]
  }
}
```

## Project Structure

```text
dep-risk-scanner/
├── backend/
│   ├── main.go
│   ├── handlers/
│   │   └── scan.go
│   ├── osv/
│   │   └── client.go
│   ├── ai/
│   │   └── summarize.go
│   └── parser/
│       └── deps.go
├── frontend/
│   ├── app/
│   │   ├── layout.tsx
│   │   └── page.tsx
│   ├── components/
│   │   ├── AISummary.tsx
│   │   ├── FilterBar.tsx
│   │   ├── RiskCard.tsx
│   │   ├── StatsBar.tsx
│   │   └── UploadZone.tsx
│   └── lib/
│       ├── api.ts
│       └── types.ts
└── README.md
```
