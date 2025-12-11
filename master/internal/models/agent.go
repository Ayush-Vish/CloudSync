package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AgentStatus string

const (
	StatusActive         AgentStatus = "active"
	StatusInactive       AgentStatus = "inactive"
	StatusUnhealthy      AgentStatus = "unhealthy"
	StatusDecommissioned AgentStatus = "decommissioned"
)

type Agent struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	// Links this Agent to the User/Admin who registered it.
	// We make it nullable (*uuid.UUID) so we can support "System Agents"
	// or unclaimable nodes if needed, though usually strict ownership is better.
	UserID uuid.UUID `gorm:"type:uuid;not null;index"`

	// Hardware Specs
	TotalStorageOffered uint64 `gorm:"type:bigint;not null"`
	StorageUsed         uint64 `gorm:"type:bigint;not null;default:0"`
	MacAddress          string `gorm:"type:varchar(17);unique;not null;default:'00:00:00:00:00:00'"`
	StoragePath         string `gorm:"type:text"`

	// Lifecycle
	Status        AgentStatus `gorm:"type:varchar(20);not null;default:'inactive'"`
	LastHeartbeat *time.Time
	InitialUptime uint64 `gorm:"type:bigint"`

	// Network
	LastKnownIP *string `gorm:"type:inet"`
}

// BeforeCreate generates a UUID
func (agent *Agent) BeforeCreate(tx *gorm.DB) (err error) {
	if agent.ID == uuid.Nil {
		agent.ID = uuid.New()
	}
	return
}
