package domain

import "context"

// CommandRepository defines the interface for command persistence.
type CommandRepository interface {
	Create(ctx context.Context, cmd *Command) error
	GetByID(ctx context.Context, id int64) (*Command, error)
	Update(ctx context.Context, cmd *Command) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter CommandFilter) ([]Command, error)
	// AddTag adds a tag to a command.
	AddTag(ctx context.Context, commandID, tagID int64) error
	// RemoveTag removes a tag from a command.
	RemoveTag(ctx context.Context, commandID, tagID int64) error
}

// CategoryRepository defines the interface for category persistence.
type CategoryRepository interface {
	Create(ctx context.Context, category *Category) error
	GetByID(ctx context.Context, id int64) (*Category, error)
	GetByName(ctx context.Context, name string) (*Category, error)
	List(ctx context.Context) ([]Category, error)
	Delete(ctx context.Context, id int64) error
}

// TagRepository defines the interface for tag persistence.
type TagRepository interface {
	Create(ctx context.Context, tag *Tag) error
	GetByID(ctx context.Context, id int64) (*Tag, error)
	GetByName(ctx context.Context, name string) (*Tag, error)
	List(ctx context.Context) ([]Tag, error)
	Delete(ctx context.Context, id int64) error
}

// BookmarkRepository defines the interface for bookmark persistence.
type BookmarkRepository interface {
	Create(ctx context.Context, bookmark *Bookmark) error
	List(ctx context.Context) ([]Bookmark, error)
	Delete(ctx context.Context, id int64) error
	GetByPath(ctx context.Context, path string) (*Bookmark, error)
	DeleteByPath(ctx context.Context, path string) error
}

// CommandFilter represents filter criteria for listing commands.
type CommandFilter struct {
	SearchText string
	CategoryID *int64
	TagID      *int64
}
