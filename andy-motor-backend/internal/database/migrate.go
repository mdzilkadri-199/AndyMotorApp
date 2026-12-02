package database

import (
	"fmt"

	"gorm.io/gorm"
)

// Migrate menjalankan GORM AutoMigrate untuk model yang diberikan.
// Tanpa model, fungsi ini tidak melakukan apa-apa.
//
// Hanya untuk development: AutoMigrate menambah tabel, kolom, dan index, tetapi tidak
// menghapus atau mengubah kolom yang sudah ada dan tidak punya riwayat maupun rollback.
// Strategi migrasi untuk production ditentukan di tahap berikutnya.
func Migrate(db *gorm.DB, models ...any) error {
	if len(models) == 0 {
		return nil
	}
	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("database migration failed: %w", err)
	}
	return nil
}
