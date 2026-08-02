// Package scan defines the core data types shared across fetch, checks, and
// report layers, and orchestrates concurrent account/region scans.
package scan

import "time"

// Severity ranks how urgent a Finding is. Values are ordered low < medium <
// high < critical via Ordinal.
type Severity string

const (
	// SeverityLow marks a finding as informational/low priority (e.g. a
	// missing non-critical tag, an orphaned snapshot).
	SeverityLow Severity = "low"
	// SeverityMedium marks a finding as worth reviewing but not urgent
	// (e.g. an instance running a disallowed class).
	SeverityMedium Severity = "medium"
	// SeverityHigh marks a finding as urgent (e.g. a stale snapshot past
	// the configured max age).
	SeverityHigh Severity = "high"
	// SeverityCritical marks a finding as requiring immediate attention
	// (e.g. an instance with no snapshot at all).
	SeverityCritical Severity = "critical"
)

// Ordinal returns the relative rank of a severity, higher is more urgent.
// Unrecognized severities rank below SeverityLow.
func (s Severity) Ordinal() int {
	switch s {
	case SeverityLow:
		return 1
	case SeverityMedium:
		return 2
	case SeverityHigh:
		return 3
	case SeverityCritical:
		return 4
	default:
		return 0
	}
}

// DBInstance is the subset of RDS instance data the checks operate on.
type DBInstance struct {
	// Identifier is the RDS DBInstanceIdentifier.
	Identifier string
	// InstanceClass is the RDS DBInstanceClass (e.g. "db.t3.micro").
	InstanceClass string
	// Engine is the RDS database engine (e.g. "postgres", "mysql").
	Engine string
	// Status is the RDS DBInstanceStatus (e.g. "available", "stopped").
	Status string
	// Tags is the instance's tag set, keyed by tag key.
	Tags map[string]string
}

// DBSnapshot is the subset of RDS snapshot data the checks operate on.
type DBSnapshot struct {
	// Identifier is the RDS DBSnapshotIdentifier.
	Identifier string
	// SourceInstanceID is the DBInstanceIdentifier this snapshot was taken
	// from. The source instance may no longer exist.
	SourceInstanceID string
	// SnapshotType is either "manual" or "automated".
	SnapshotType string
	// Status is the RDS snapshot status (e.g. "available", "creating").
	Status string
	// CreateTime is when the snapshot was created.
	CreateTime time.Time
	// Tags is the snapshot's tag set, keyed by tag key.
	Tags map[string]string
}

// Finding is a single audit result produced by a check.
type Finding struct {
	// Account is the name of the account the finding was found in, as
	// given in the accounts file (or "default" for the implicit account).
	Account string `json:"account"`
	// Region is the AWS region the finding was found in.
	Region string `json:"region"`
	// ResourceType is either "db-instance" or "db-snapshot".
	ResourceType string `json:"resource_type"`
	// ResourceID is the identifier of the flagged instance or snapshot.
	ResourceID string `json:"resource_id"`
	// CheckName identifies which check produced the finding (e.g.
	// "snapshot-age", "instance-class", "missing-tags",
	// "orphaned-snapshot").
	CheckName string `json:"check_name"`
	// Severity ranks how urgent the finding is.
	Severity Severity `json:"severity"`
	// Message is a human-readable description of the finding.
	Message string `json:"message"`
	// Details holds extra structured context specific to the check (e.g.
	// which tags are missing, the snapshot's age). May be nil.
	Details map[string]string `json:"details,omitempty"`
}

// ScanTarget identifies one account/region pair to audit.
type ScanTarget struct {
	// Account is the name of the account, as given in the accounts file
	// (or "default" for the implicit account).
	Account string
	// Region is the AWS region to scan.
	Region string
	// Profile and RoleARN describe how to obtain credentials for Account;
	// exactly one is expected to be set (Profile may be empty to mean the
	// default credential chain).
	Profile string
	// RoleARN, if set, is assumed via STS after loading the base
	// credentials (default chain or Profile).
	RoleARN string
	// ExternalID is an optional STS external ID condition to pass when
	// assuming RoleARN.
	ExternalID string
}

// RegionData is the raw fetched state for a single ScanTarget, passed to
// the checks package.
type RegionData struct {
	// Instances is every DB instance visible in the target account/region.
	Instances []DBInstance
	// Snapshots is every DB snapshot (manual and automated) visible in the
	// target account/region.
	Snapshots []DBSnapshot
}

// Outcome is the result of scanning a single ScanTarget: either Findings on
// success, or Err on failure. A failed target does not abort the overall
// scan.
type Outcome struct {
	// Target is the account/region this outcome corresponds to.
	Target ScanTarget
	// Findings is the set of findings produced for Target. Empty/nil on
	// error, or if the scan was clean.
	Findings []Finding
	// Err is non-nil if fetching or scanning Target failed.
	Err error
}
