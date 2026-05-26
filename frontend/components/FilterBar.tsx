import { SeverityLevel } from '../lib/types'

// null means "show all"
export type FilterValue = SeverityLevel | null

interface Props {
  active: FilterValue
  onChange: (value: FilterValue) => void
}

const filters: { label: string; value: FilterValue }[] = [
  { label: 'All',      value: null },
  { label: 'Critical', value: 'CRITICAL' },
  { label: 'High',     value: 'HIGH' },
  { label: 'Medium',   value: 'MEDIUM' },
  { label: 'Clean',    value: 'NONE' },
]

export default function FilterBar({ active, onChange }: Props) {
  return (
    <div style={{ display: 'flex', gap: 6, marginBottom: 16, flexWrap: 'wrap' }}>
      {filters.map(({ label, value }) => {
        const isActive = active === value

        return (
          <button
            key={label}
            onClick={() => onChange(value)}
            style={{
              fontSize: 12,
              padding: '4px 14px',
              borderRadius: 99,
              border: '0.5px solid var(--color-border-secondary)',
              background: isActive ? 'var(--color-background-secondary)' : 'var(--color-background-primary)',
              color: isActive ? 'var(--color-text-primary)' : 'var(--color-text-secondary)',
              cursor: 'pointer',
              fontWeight: isActive ? 500 : 400,
              transition: 'all 0.15s ease',
            }}
          >
            {label}
          </button>
        )
      })}
    </div>
  )
}