import { ScanResponse } from './types'

// Read the backend URL from environment variable.
const API_URL = process.env.NEXT_PUBLIC_API_URL

export async function scanFile(file: File): Promise<ScanResponse> {
  const formData = new FormData()
  formData.append('file', file) 

  const response = await fetch(`${API_URL}/scan`, {
    method: 'POST',
    body: formData,
  })

  if (!response.ok) {
    const error = await response.json().catch(() => ({ error: 'Unknown error' }))
    throw new Error(error.error || `Server error: ${response.status}`)
  }

  return response.json() as Promise<ScanResponse>
}