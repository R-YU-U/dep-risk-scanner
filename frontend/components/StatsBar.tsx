import { DepResult } from '../lib/types'

interface Props {
  deps: DepResult[]
}

export default function StatsBar({ deps }: Props) {
  // Count how many deps fall into each severity bucket
  // .filter() works like JavaScript's array filter
  const counts = {
    critical: deps.filter(d => d.worstSeverity === 'CRITICAL').length,
    high:     deps.filter(d => d.worstSeverity === 'HIGH').length,
    medium:   deps.filter(d => d.worstSeverity === 'MEDIUM').length,
    clean:    deps.filter(d => d.worstSeverity === 'NONE' || d.worstSeverity === 'LOW').length,
  }

  const stats = [
    { label: 'Critical', count: counts.critical, color: '#E24B4A' },
    { label: 'High',     count: counts.high,     color: '#BA7517' },
    { label: 'Medium',   count: counts.medium,   color: '#185FA5' },
    { label: 'Clean',    count: counts.clean,    color: '#3B6D11' },
  ]

  return (
    <div style={{ display: 'flex', gap: 10, marginBottom: 16 }}>
      {stats.map(({ label, count, color }) => (
        <div key={label} style={{
          flex: 1,
          background: 'var(--color-background-secondary)',
          borderRadius: 8,
          padding: '12px 14px',
        }}>
          <p style={{ fontSize: 11, color: 'var(--color-text-secondary)', margin: '0 0 4px' }}>
            {label}
          </p>
          <p style={{ fontSize: 22, fontWeight: 500, color, margin: 0 }}>
            {count}
          </p>
        </div>
      ))}
    </div>
  )
}