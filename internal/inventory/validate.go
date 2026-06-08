package inventory

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	reName    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	reVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+(\.[0-9]+)?$`)
	reDate    = regexp.MustCompile(`^(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])-[0-9]{4}$`)
)

var validVersionUpgrade = map[string]bool{
	"weekly":        true,
	"monthly":       true,
	"quarterly":     true,
	"biannual":      true,
	"annual":        true,
	"as-needed":     true,
	"azure-managed": true,
}

var validBackupVerification = map[string]bool{
	"daily":         true,
	"weekly":        true,
	"monthly":       true,
	"quarterly":     true,
	"as-needed":     true,
	"azure-managed": true,
}

// Validate checks all required fields and enum values on a parsed Inventory.
// Returns a combined error listing every violation found, not just the first.
func Validate(inv *Inventory) error {
	var errs []string

	// name
	if inv.Name == "" {
		errs = append(errs, "name: required")
	} else if !reName.MatchString(inv.Name) {
		errs = append(errs, fmt.Sprintf("name: %q does not match pattern ^[a-z0-9][a-z0-9-]*$", inv.Name))
	}

	// type
	switch inv.Type {
	case TypeWorkload, TypeService:
	default:
		errs = append(errs, fmt.Sprintf("type: %q is not valid (workload|service)", inv.Type))
	}

	// environment
	switch inv.Environment {
	case EnvProduction, EnvDevelopment, EnvStaging:
	default:
		errs = append(errs, fmt.Sprintf("environment: %q is not valid (production|development|staging)", inv.Environment))
	}

	// version
	if inv.Version == "" {
		errs = append(errs, "version: required")
	} else if !reVersion.MatchString(inv.Version) {
		errs = append(errs, fmt.Sprintf("version: %q does not match semver pattern", inv.Version))
	}

	// date_last_update
	if inv.DateLastUpdate == "" {
		errs = append(errs, "date_last_update: required")
	} else if !reDate.MatchString(inv.DateLastUpdate) {
		errs = append(errs, fmt.Sprintf("date_last_update: %q does not match MM-DD-YYYY", inv.DateLastUpdate))
	}

	// criticality
	switch inv.Criticality {
	case CriticalityCritical, CriticalityHigh, CriticalityMedium, CriticalityLow:
	default:
		errs = append(errs, fmt.Sprintf("criticality: %q is not valid (critical|high|medium|low)", inv.Criticality))
	}

	// owner
	if inv.Owner == "" {
		errs = append(errs, "owner: required")
	}

	// team
	if inv.Team == "" {
		errs = append(errs, "team: required")
	}

	// deployment_method
	switch inv.DeploymentMethod {
	case DeployHelm, DeployBicep, DeployTerraform, DeployManual, DeployManaged:
	default:
		errs = append(errs, fmt.Sprintf("deployment_method: %q is not valid (helm|bicep|terraform|manual|managed)", inv.DeploymentMethod))
	}

	// depends_on — required field, empty slice is valid
	if inv.DependsOn == nil {
		errs = append(errs, "depends_on: required (use [] for no dependencies)")
	}

	// maintenance_schedule
	if !validVersionUpgrade[inv.MaintenanceSchedule.VersionUpgrade] {
		errs = append(errs, fmt.Sprintf(
			"maintenance_schedule.version_upgrade: %q is not valid",
			inv.MaintenanceSchedule.VersionUpgrade,
		))
	}
	if !validBackupVerification[inv.MaintenanceSchedule.BackupVerification] {
		errs = append(errs, fmt.Sprintf(
			"maintenance_schedule.backup_verification: %q is not valid",
			inv.MaintenanceSchedule.BackupVerification,
		))
	}

	if len(errs) == 0 {
		return nil
	}

	return fmt.Errorf("inventory validation failed for %q:\n  %s", inv.Name, strings.Join(errs, "\n  "))
}