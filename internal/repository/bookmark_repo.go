package repository

import (
	"cmd-history-mate/internal/domain"
	"context"
	"database/sql"
)

type BookmarkRepository struct {
	db *sql.DB
}

func NewBookmarkRepository(db *sql.DB) *BookmarkRepository {
	return &BookmarkRepository{db: db}
}

func (r *BookmarkRepository) Create(ctx context.Context, bookmark *domain.Bookmark) error {
	res, err := r.db.ExecContext(ctx, "INSERT INTO bookmarks (path, name) VALUES (?, ?)", bookmark.Path, bookmark.Name)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	bookmark.ID = id
	return nil
}

func (r *BookmarkRepository) List(ctx context.Context) ([]domain.Bookmark, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, path, name FROM bookmarks ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var bookmarks []domain.Bookmark
	for rows.Next() {
		var b domain.Bookmark
		var name sql.NullString
		if err := rows.Scan(&b.ID, &b.Path, &name); err != nil {
			return nil, err
		}
		b.Name = name.String
		bookmarks = append(bookmarks, b)
	}
	return bookmarks, nil
}

func (r *BookmarkRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM bookmarks WHERE id = ?", id)
	return err
}

func (r *BookmarkRepository) GetByPath(ctx context.Context, path string) (*domain.Bookmark, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, path, name FROM bookmarks WHERE path = ?", path)
	var b domain.Bookmark
	var name sql.NullString
	if err := row.Scan(&b.ID, &b.Path, &name); err != nil {
		return nil, err
	}
	b.Name = name.String
	return &b, nil
}

func (r *BookmarkRepository) DeleteByPath(ctx context.Context, path string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM bookmarks WHERE path = ?", path)
	return err
}
