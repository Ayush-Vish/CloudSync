package models

func GetAllModels() []interface{} {
	return []interface{}{
		&User{},
		&Agent{},
	}
}
