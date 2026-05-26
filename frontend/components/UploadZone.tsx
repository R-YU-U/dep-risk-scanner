'use client'

import { useState, useRef, DragEvent } from 'react'

interface Props {
  onFileSelect: (file: File) => void  
  isLoading: boolean
}

export default function UploadZone({ onFileSelect, isLoading }: Props) {
  const [isDragging, setIsDragging] = useState(false)
  const inputRef = useRef<HTMLInputElement>(null) 

  // Called when user drops a file onto the zone
  const handleDrop = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault() 
    setIsDragging(false)

    const file = e.dataTransfer.files[0]
    if (file) validateAndSelect(file)
  }

  // Called when user picks a file via the dialog
  const handleFileInput = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (file) validateAndSelect(file)
  }

  const validateAndSelect = (file: File) => {
    const validNames = ['package.json', 'go.mod']
    const isValid = validNames.some(name => file.name.endsWith(name))

    if (!isValid) {
      alert('Please upload a package.json or go.mod file')
      return
    }

    onFileSelect(file)
  }

  return (
    <div
      onClick={() => inputRef.current?.click()} 
      onDrop={handleDrop}
      onDragOver={(e) => { e.preventDefault(); setIsDragging(true) }}
      onDragLeave={() => setIsDragging(false)}
      style={{
        border: `2px dashed ${isDragging ? '#7F77DD' : 'var(--border-color, #ddd)'}`,
        borderRadius: '12px',
        padding: '48px 24px',
        textAlign: 'center',
        cursor: isLoading ? 'not-allowed' : 'pointer',
        background: isDragging ? '#EEEDFE' : 'var(--color-background-secondary)',
        transition: 'all 0.2s ease',
        opacity: isLoading ? 0.6 : 1,
      }}
    >
      {/* Hidden file input — clicking the div triggers this */}
      <input
        ref={inputRef}
        type="file"
        accept=".json,.mod"
        onChange={handleFileInput}
        style={{ display: 'none' }}
        disabled={isLoading}
      />

      {isLoading ? (
        <>
          <p style={{ fontSize: 32, margin: '0 0 8px' }}>⏳</p>
          <p style={{ fontWeight: 500, margin: '0 0 4px', color: 'var(--color-text-primary)' }}>
            Scanning dependencies...
          </p>
          <p style={{ fontSize: 14, color: 'var(--color-text-secondary)', margin: 0 }}>
            Fetching CVE data and generating AI summary
          </p>
        </>
      ) : (
        <>
          <p style={{ fontSize: 32, margin: '0 0 8px' }}>📦</p>
          <p style={{ fontWeight: 500, margin: '0 0 4px', color: 'var(--color-text-primary)' }}>
            Drop your file here or click to browse
          </p>
          <p style={{ fontSize: 14, color: 'var(--color-text-secondary)', margin: 0 }}>
            Supports <code>package.json</code> and <code>go.mod</code>
          </p>
        </>
      )}
    </div>
  )
}