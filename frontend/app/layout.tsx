import type { Metadata } from 'next'
import './globals.css'

export const metadata: Metadata = {
  title: 'Dependency Risk Scanner',
  description: 'Scan package.json and go.mod for CVE vulnerabilities',
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  )
}