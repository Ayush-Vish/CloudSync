package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Define User Roles
type UserRole string

const (
	RoleUser  UserRole = "user"  // Standard uploader
	RoleAdmin UserRole = "admin" // Platform manager (earns fees)
)

type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	// Identity
	Email        string   `gorm:"uniqueIndex;not null"`
	PasswordHash string   `gorm:"not null"`
	Name         string   `gorm:"not null"`
	Role         UserRole `gorm:"type:varchar(10);default:'user';not null"`

	Agents []Agent `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	// Future: Wallet/Earnings for Admins or Node Providers
	// WalletBalance float64
}

// BeforeCreate generates a UUID
func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	// Default role if missing
	if u.Role == "" {
		u.Role = RoleUser
	}
	return
}
