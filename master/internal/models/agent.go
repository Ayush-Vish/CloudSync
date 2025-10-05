package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Define the ENUM types as constants in Go for clarity
type AgentStatus string

const (
	StatusActive         AgentStatus = "active"
	StatusInactive       AgentStatus = "inactive"
	StatusUnhealthy      AgentStatus = "unhealthy"
	StatusDecommissioned AgentStatus = "decommissioned"
)

// Agent represents the 'agents' table in the database.
type Agent struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	// Storage Capacity
	TotalStorageOffered uint64 `gorm:"type:bigint;not null"`
	StorageUsed         uint64 `gorm:"type:bigint;not null;default:0"`
	MacAddress          string `gorm:"type:varchar(17);unique;not null;default:'00:00:00:00:00:00'"`
	StoragePath         string `gorm:"type:text"`

	// Status & Lifecycle
	Status        AgentStatus `gorm:"type:agent_status;not null;default:'inactive'"`
	LastHeartbeat *time.Time
	InitialUptime uint64 `gorm:"type:bigint"`

	// --- THIS IS THE FIX ---
	// Network Info
	// Changed from string to *string to make the column nullable.
	LastKnownIP *string `gorm:"type:inet"`
}

// BeforeCreate is a GORM hook that runs before a record is created.
// We use it here to automatically generate a UUID for the new agent.
func (agent *Agent) BeforeCreate(tx *gorm.DB) (err error) {
	agent.ID = uuid.New()
	return
}
