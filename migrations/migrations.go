package migrations

import (
	"embed"
	"fmt"
	"sort"
	"strings"

	"gorm.io/gorm"
)

//go:embed *.up.sql
var files embed.FS

func Run(db *gorm.DB) error {
	entries, err := files.ReadDir(".")
	if err != nil {
		return err
	}

	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names) // 001, 002, 003...

	for _, name := range names {
		b, err := files.ReadFile(name)
		if err != nil {
			return err
		}
		sqlText := strings.TrimSpace(string(b))
		if sqlText == "" {
			return fmt.Errorf("migration %s is empty", name)
		}
		if err := db.Exec(sqlText).Error; err != nil {
			return fmt.Errorf("migration %s failed: %w", name, err)
		}
		fmt.Println("applied:", name)
	}
	return nil
}
