import { AISummaryData, SeverityLevel } from '../lib/types'

interface Props {
  data: AISummaryData
}

// Map severity level to colors
const severityStyles: Record<SeverityLevel, { bg: string; border: string; text: string; badge: string }> = {
  CRITICAL: { bg: '#FCEBEB', border: '#F09595', text: '#791F1F', badge: '#A32D2D' },
  HIGH:     { bg: '#FAEEDA', border: '#FAC775', text: '#633806', badge: '#854F0B' },
  MEDIUM:   { bg: '#E6F1FB', border: '#85B7EB', text: '#0C447C', badge: '#185FA5' },
  LOW:      { bg: '#EAF3DE', border: '#97C459', text: '#27500A', badge: '#3B6D11' },
  NONE:     { bg: '#EAF3DE', border: '#97C459', text: '#27500A', badge: '#3B6D11' },
}

const severityLabel: Record<SeverityLevel, string> = {
  CRITICAL: '⚠ Critical Risk',
  HIGH:     '⚠ High Risk',
  MEDIUM:   '⚡ Medium Risk',
  LOW:      '✓ Low Risk',
  NONE:     '✓ No Vulnerabilities',
}

export default function AISummary({ data }: Props) {
  const style = severityStyles[data.overallRisk] ?? severityStyles.MEDIUM

  return (
    <div style={{
      background: style.bg,
      border: `0.5px solid ${style.border}`,
      borderRadius: '12px',
      padding: '16px 20px',
      marginBottom: '20px',
    }}>
      {/* Header row */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 10 }}>
        <span style={{
          background: style.badge,
          color: '#fff',
          fontSize: 11,
          fontWeight: 500,
          padding: '3px 10px',
          borderRadius: 99,
        }}>
          {severityLabel[data.overallRisk]}
        </span>
        <span style={{ fontSize: 13, fontWeight: 500, color: style.text }}>
          AI Security Summary
        </span>
      </div>

      {/* Recommendations as bullet list */}
      <ul style={{ margin: 0, paddingLeft: '16px' }}>
        {data.recommendations.map((rec, i) => (
          <li key={i} style={{
            fontSize: 13,
            color: style.text,
            lineHeight: 1.6,
            marginBottom: i < data.recommendations.length - 1 ? 4 : 0,
          }}>
            {rec}
          </li>
        ))}
      </ul>
    </div>
  )
}