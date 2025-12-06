package repository

import (
	"context"
	"database/sql"
	"log"

	"cmd-history-mate/internal/domain"
)

func Seed(ctx context.Context, db *sql.DB) error {
	// Check if data exists
	var count int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM commands").Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil // Already seeded
	}

	log.Println("Seeding database...")

	catRepo := NewCategoryRepository(db)
	tagRepo := NewTagRepository(db)
	cmdRepo := NewCommandRepository(db)

	// Categories
	cats := []string{"File System", "Network", "System", "Disk", "Search", "Process"}
	catMap := make(map[string]int64)
	for _, c := range cats {
		cat := &domain.Category{Name: c}
		if err := catRepo.Create(ctx, cat); err != nil {
			return err
		}
		catMap[c] = cat.ID
	}

	// Tags
	tags := []string{"common", "dangerous", "info", "admin"}
	tagMap := make(map[string]int64)
	for _, t := range tags {
		tag := &domain.Tag{Name: t}
		if err := tagRepo.Create(ctx, tag); err != nil {
			return err
		}
		tagMap[t] = tag.ID
	}

	// Commands
	commands := []struct {
		Cmd      string
		Desc     string
		Category string
		Tags     []string
	}{
		{"ls -lah", "List all files with details", "File System", []string{"common"}},
		{"cd ..", "Go up one directory", "File System", []string{"common"}},
		{"cp -r source dest", "Copy directory recursively", "File System", []string{"common"}},
		{"rm -rf /path/to/dir", "Remove directory recursively (Force)", "File System", []string{"dangerous", "admin"}},
		{"df -h", "Show disk usage", "Disk", []string{"info"}},
		{"du -sh *", "Show directory sizes", "Disk", []string{"info"}},
		{"ip a", "Show IP addresses", "Network", []string{"info"}},
		{"ping google.com", "Check connectivity", "Network", []string{"common"}},
		{"ps aux | grep name", "Find process by name", "Process", []string{"common"}},
		{"kill -9 pid", "Kill process forcefully", "Process", []string{"admin", "dangerous"}},
		{"top", "Show system processes", "Process", []string{"info"}},
		{"find . -name '*.go'", "Find Go files", "Search", []string{"common"}},
		{"grep -r 'text' .", "Search text in files", "Search", []string{"common"}},
		{"chmod +x file", "Make file executable", "File System", []string{"admin"}},
		{"chown user:group file", "Change file owner", "File System", []string{"admin"}},
		{"tar -czvf archive.tar.gz dir", "Compress directory", "File System", []string{"common"}},
		{"uname -a", "Show system info", "System", []string{"info"}},
	}

	for _, c := range commands {
		catID := catMap[c.Category]
		cmd := &domain.Command{
			CmdText:     c.Cmd,
			Description: c.Desc,
			CategoryID:  &catID,
		}
		if err := cmdRepo.Create(ctx, cmd); err != nil {
			return err
		}
		for _, t := range c.Tags {
			if err := cmdRepo.AddTag(ctx, cmd.ID, tagMap[t]); err != nil {
				return err
			}
		}
	}

	log.Println("Seeding completed.")
	return nil
}
