package domain

import "time"

// Category represents a command category (e.g., "File System", "Network").
type Category struct {
	ID   int64
	Name string
}

// Tag represents a label for commands (e.g., "urgent", "daily").
type Tag struct {
	ID   int64
	Name string
}

// Command represents a shell command with metadata.
type Command struct {
	ID          int64
	CmdText     string
	Description string
	CategoryID  *int64 // Nullable
	Category    *Category
	Tags        []Tag
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
