// A single vulnerability from the OSV API
export interface Vulnerability {
  id: string        
  summary: string   
  severity: OsvSeverity[]
}

export interface OsvSeverity {
  type: string    
  score: string   
}

// Severity levels
export type SeverityLevel = 'CRITICAL' | 'HIGH' | 'MEDIUM' | 'LOW' | 'NONE'

// One dependency and all its vulnerabilities
export interface DepResult {
  name: string
  version: string
  ecosystem: string
  vulns: Vulnerability[]
  worstSeverity: SeverityLevel
}

// The AI-generated summary block
export interface AISummaryData {
  overallRisk: SeverityLevel
  recommendations: string[]
}

// The full response from POST /scan
export interface ScanResponse {
  deps: DepResult[]
  aiSummary: AISummaryData
}