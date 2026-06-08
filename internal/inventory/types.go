package inventory

// Type represents the kind of inventory entry.
type Type string

const (
    TypeWorkload Type = "workload"
    TypeService  Type = "service"
)

// Environment represents the deployment environment.
type Environment string

const (
    EnvProduction  Environment = "production"
    EnvDevelopment Environment = "development"
    EnvStaging     Environment = "staging"
)

// Criticality represents operational importance.
type Criticality string

const (
    CriticalityCritical Criticality = "critical"
    CriticalityHigh     Criticality = "high"
    CriticalityMedium   Criticality = "medium"
    CriticalityLow      Criticality = "low"
)

// DeploymentMethod represents how a service is deployed.
type DeploymentMethod string

const (
    DeployHelm      DeploymentMethod = "helm"
    DeployBicep     DeploymentMethod = "bicep"
    DeployTerraform DeploymentMethod = "terraform"
    DeployManual    DeploymentMethod = "manual"
    DeployManaged   DeploymentMethod = "managed"
)

// MaintenanceSchedule holds cadence fields for a service.
type MaintenanceSchedule struct {
    VersionUpgrade     string `yaml:"version_upgrade"`
    BackupVerification string `yaml:"backup_verification"`
}

// SLA holds optional service level targets.
type SLA struct {
    Availability string `yaml:"availability,omitempty"`
    RTO          string `yaml:"rto,omitempty"`
    RPO          string `yaml:"rpo,omitempty"`
}

// AdditionalLink is a labeled URL.
type AdditionalLink struct {
    Label string `yaml:"label"`
    URL   string `yaml:"url"`
}

// Inventory is the top-level struct for an inventory YAML file.
type Inventory struct {
    Name                string              `yaml:"name"`
    Type                Type                `yaml:"type"`
    Environment         Environment         `yaml:"environment"`
    Version             string              `yaml:"version"`
    DateLastUpdate      string              `yaml:"date_last_update"`
    Criticality         Criticality         `yaml:"criticality"`
    Owner               string              `yaml:"owner"`
    Team                string              `yaml:"team"`
    DeploymentMethod    DeploymentMethod    `yaml:"deployment_method"`
    URL                 string              `yaml:"url,omitempty"`
    DependsOn           []string            `yaml:"depends_on"`
    MaintenanceSchedule MaintenanceSchedule `yaml:"maintenance_schedule"`
    SLA                 *SLA                `yaml:"sla,omitempty"`
    RunbookPath         string              `yaml:"runbook_path,omitempty"`
    AdditionalLinks     []AdditionalLink    `yaml:"additional_links,omitempty"`
}