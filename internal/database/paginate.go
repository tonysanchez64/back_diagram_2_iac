package database

import "gorm.io/gorm"

// Paginate is a GORM Scope that applies Limit and Offset based on page and limit parameters.
func Paginate(page, limit int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		offset := (page - 1) * limit
		return db.Offset(offset).Limit(limit)
	}
}
