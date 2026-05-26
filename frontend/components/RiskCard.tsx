"use client";

import { DepResult, SeverityLevel } from "../lib/types";

interface Props {
  dep: DepResult;
}

const borderColor: Record<SeverityLevel, string> = {
  CRITICAL: "#E24B4A",
  HIGH: "#EF9F27",
  MEDIUM: "#378ADD",
  LOW: "#639922",
  NONE: "#639922",
};

const badgeStyle: Record<SeverityLevel, { bg: string; color: string }> = {
  CRITICAL: { bg: "#FCEBEB", color: "#A32D2D" },
  HIGH: { bg: "#FAEEDA", color: "#633806" },
  MEDIUM: { bg: "#E6F1FB", color: "#185FA5" },
  LOW: { bg: "#EAF3DE", color: "#27500A" },
  NONE: { bg: "#EAF3DE", color: "#27500A" },
};

export default function RiskCard({ dep }: Props) {
  const severity = dep.worstSeverity;
  const badge = badgeStyle[severity];
  const vulns = Array.isArray(dep.vulns) ? dep.vulns : [];

  // Get the highest CVSS score from a vuln's severity array
  const getScore = (
    scores:
      | { type: string; score: string }[]
      | { type: string; score: string }
      | null
      | undefined,
  ) => {
    const normalizedScores = Array.isArray(scores)
      ? scores
      : scores
        ? [scores]
        : [];

    if (!normalizedScores.length) return null;

    const nums = normalizedScores
      .map((s) => parseFloat(s.score))
      .filter((n) => !isNaN(n));
    return nums.length ? Math.max(...nums).toFixed(1) : null;
  };

  // Copy fix command to clipboard
  const copyFix = (pkg: string, ecosystem: string) => {
    const cmd =
      ecosystem === "npm"
        ? `npm install ${pkg}@latest`
        : `go get ${pkg}@latest`;
    navigator.clipboard.writeText(cmd).then(() => alert(`Copied: ${cmd}`));
  };

  return (
    <div
      style={{
        background: "var(--color-background-primary)",
        borderRadius: 12,
        padding: "14px 16px",
        borderLeft: `3px solid ${borderColor[severity]}`,
        marginBottom: 10,
        border: `0.5px solid var(--color-border-tertiary)`,
        borderLeftWidth: 3,
        borderLeftColor: borderColor[severity],
      }}
    >
      {/* Card header */}
      <div
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          marginBottom: vulns.length ? 10 : 0,
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
          <span
            style={{
              fontSize: 14,
              fontWeight: 500,
              color: "var(--color-text-primary)",
            }}
          >
            {dep.name}
          </span>
          <span style={{ fontSize: 12, color: "var(--color-text-tertiary)" }}>
            {dep.version}
          </span>
          <span
            style={{
              fontSize: 11,
              color: "var(--color-text-tertiary)",
              background: "var(--color-background-secondary)",
              padding: "1px 6px",
              borderRadius: 4,
            }}
          >
            {dep.ecosystem}
          </span>
        </div>

        {/* Severity badge */}
        <span
          style={{
            fontSize: 11,
            fontWeight: 500,
            padding: "3px 10px",
            borderRadius: 99,
            background: badge.bg,
            color: badge.color,
          }}
        >
          {severity === "NONE" ? "CLEAN" : severity}
        </span>
      </div>

      {/* Vulnerability rows */}
      {vulns.map((vuln, i) => {
        const score = getScore(vuln.severity);
        return (
          <div
            key={i}
            style={{
              background: "var(--color-background-secondary)",
              borderRadius: 6,
              padding: "8px 10px",
              marginTop: 8,
              fontSize: 12,
            }}
          >
            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                marginBottom: 4,
              }}
            >
              <span
                style={{
                  color: "var(--color-text-secondary)",
                  fontFamily: "monospace",
                }}
              >
                {vuln.id}
              </span>
              {score && (
                <span
                  style={{
                    fontSize: 11,
                    fontWeight: 500,
                    padding: "1px 8px",
                    borderRadius: 99,
                    background: badge.bg,
                    color: badge.color,
                  }}
                >
                  {score}
                </span>
              )}
            </div>
            <p
              style={{
                margin: 0,
                color: "var(--color-text-primary)",
                lineHeight: 1.5,
              }}
            >
              {vuln.summary || "No summary available."}
            </p>
          </div>
        );
      })}

      {/* Copy fix button — only shown if there are vulns */}
      {vulns.length > 0 && (
        <button
          onClick={() => copyFix(dep.name, dep.ecosystem)}
          style={{
            marginTop: 10,
            fontSize: 11,
            padding: "3px 10px",
            borderRadius: 6,
            border: `0.5px solid ${borderColor[severity]}`,
            background: "transparent",
            color: badge.color,
            cursor: "pointer",
          }}
        >
          Copy fix command →
        </button>
      )}
    </div>
  );
}
