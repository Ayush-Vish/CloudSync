// master/internal/db/migrate.go
package db

import (
	"log"
	"strings"

	"github.com/Ayush-Vish/CloudSync/master/internal/models"
	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) {
	createCustomTypes(db)

	// Get all registered models
	allModels := models.GetAllModels()

	// Run AutoMigrate
	err := db.AutoMigrate(allModels...)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	log.Println("Database migration completed successfully!")
}

// in this we have to Create our own Enum types.
func createCustomTypes(db *gorm.DB) {

	err := db.Exec("CREATE TYPE agent_status AS ENUM ('active', 'inactive', 'unhealthy', 'decommissioned');").Error
	if err != nil && !isErrorTypeAlreadyExists(err) {
		log.Fatalf("Could not create agent_status type: %v", err)
	}
}

func isErrorTypeAlreadyExists(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "42710") || strings.Contains(err.Error(), "already exists"))
}
