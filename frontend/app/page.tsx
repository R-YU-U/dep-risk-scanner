"use client";

import { useState } from "react";
import { ScanResponse, DepResult, SeverityLevel } from "../lib/types";
import { scanFile } from "../lib/api";
import UploadZone from "../components/UploadZone";
import AISummary from "../components/AISummary";
import StatsBar from "../components/StatsBar";
import FilterBar, { FilterValue } from "../components/FilterBar";
import RiskCard from "../components/RiskCard";

export default function Home() {
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<ScanResponse | null>(null);
  const [filter, setFilter] = useState<FilterValue>(null);
  const [fileName, setFileName] = useState<string>("");

  const handleFileSelect = async (file: File) => {
    setIsLoading(true);
    setError(null);
    setResult(null);
    setFilter(null);
    setFileName(file.name);

    try {
      const data = await scanFile(file);
      setResult(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setIsLoading(false);
    }
  };

  // Filter the deps based on the active filter button
  const filteredDeps =
    result?.deps.filter((dep: DepResult) => {
      if (!filter) return true; // null = show all
      if (filter === "NONE")
        return dep.worstSeverity === "NONE" || dep.worstSeverity === "LOW";
      return dep.worstSeverity === filter;
    }) ?? [];

  // Sort: worst severity first so CRITICAL always appears at top
  const severityOrder: Record<SeverityLevel, number> = {
    CRITICAL: 0,
    HIGH: 1,
    MEDIUM: 2,
    LOW: 3,
    NONE: 4,
  };
  const sortedDeps = [...filteredDeps].sort(
    (a, b) => severityOrder[a.worstSeverity] - severityOrder[b.worstSeverity],
  );

  return (
    <main style={{ maxWidth: 760, margin: "0 auto", padding: "40px 20px" }}>
      {/* Header */}
      <div style={{ marginBottom: 32 }}>
        <h1 style={{ fontSize: 24, fontWeight: 500, margin: "0 0 6px" }}>
          Dependency Risk Scanner
        </h1>
        <p
          style={{
            fontSize: 14,
            color: "var(--color-text-secondary)",
            margin: 0,
          }}
        >
          Upload a <code>package.json</code> or <code>go.mod</code> to scan for
          vulnerabilities
        </p>
      </div>

      {/* Upload zone — always visible so user can re-scan */}
      <UploadZone onFileSelect={handleFileSelect} isLoading={isLoading} />

      {/* Error state */}
      {error && (
        <div
          style={{
            marginTop: 20,
            padding: "12px 16px",
            background: "#FCEBEB",
            border: "0.5px solid #F09595",
            borderRadius: 8,
            fontSize: 14,
            color: "#A32D2D",
          }}
        >
          {error}
        </div>
      )}

      {/* Results */}
      {result && (
        <div style={{ marginTop: 32 }}>
          {/* Scan metadata */}
          <p
            style={{
              fontSize: 13,
              color: "var(--color-text-secondary)",
              marginBottom: 16,
            }}
          >
            {fileName} — {result.deps.length} dependencies scanned
          </p>

          {/* AI summary banner */}
          <AISummary data={result.aiSummary} />

          {/* Counts */}
          <StatsBar deps={result.deps} />

          {/* Filter buttons */}
          <FilterBar active={filter} onChange={setFilter} />

          {/* Dep cards */}
          {sortedDeps.length === 0 ? (
            <p style={{ color: "var(--color-text-secondary)", fontSize: 14 }}>
              No dependencies match this filter.
            </p>
          ) : (
            sortedDeps.map((dep, index) => (
              <RiskCard
                key={`${dep.name}-${dep.version}-${dep.ecosystem}-${index}`}
                dep={dep}
              />
            ))
          )}
        </div>
      )}
    </main>
  );
}
