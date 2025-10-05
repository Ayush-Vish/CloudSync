package models

func GetAllModels() []interface{} {
	return []interface{}{
		&Agent{},
		// &User{},     // <-- Add your future User model here
	}
}
