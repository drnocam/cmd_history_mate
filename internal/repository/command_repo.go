package repository

import (
	"context"
	"database/sql"
	"time"

	"cmd-history-mate/internal/domain"
)

type CommandRepository struct {
	db *sql.DB
}

func NewCommandRepository(db *sql.DB) *CommandRepository {
	return &CommandRepository{db: db}
}

func (r *CommandRepository) Create(ctx context.Context, cmd *domain.Command) error {
	query := `INSERT INTO commands (cmd_text, description, category_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`
	now := time.Now()
	res, err := r.db.ExecContext(ctx, query, cmd.CmdText, cmd.Description, cmd.CategoryID, now, now)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	cmd.ID = id
	cmd.CreatedAt = now
	cmd.UpdatedAt = now
	return nil
}

func (r *CommandRepository) GetByID(ctx context.Context, id int64) (*domain.Command, error) {
	query := `
		SELECT c.id, c.cmd_text, c.description, c.category_id, cat.name, c.created_at, c.updated_at
		FROM commands c
		LEFT JOIN categories cat ON c.category_id = cat.id
		WHERE c.id = ?`

	row := r.db.QueryRowContext(ctx, query, id)

	var cmd domain.Command
	var catName sql.NullString
	var catID sql.NullInt64

	if err := row.Scan(&cmd.ID, &cmd.CmdText, &cmd.Description, &catID, &catName, &cmd.CreatedAt, &cmd.UpdatedAt); err != nil {
		return nil, err
	}

	if catID.Valid {
		cmd.CategoryID = &catID.Int64
		cmd.Category = &domain.Category{ID: catID.Int64, Name: catName.String}
	}

	// Fetch tags
	tags, err := r.getTagsForCommand(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}
	cmd.Tags = tags

	return &cmd, nil
}

func (r *CommandRepository) Update(ctx context.Context, cmd *domain.Command) error {
	query := `UPDATE commands SET cmd_text = ?, description = ?, category_id = ?, updated_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, cmd.CmdText, cmd.Description, cmd.CategoryID, time.Now(), cmd.ID)
	return err
}

func (r *CommandRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM commands WHERE id = ?", id)
	return err
}

func (r *CommandRepository) List(ctx context.Context, filter domain.CommandFilter) ([]domain.Command, error) {
	query := `
		SELECT DISTINCT c.id, c.cmd_text, c.description, c.category_id, cat.name, c.created_at, c.updated_at
		FROM commands c
		LEFT JOIN categories cat ON c.category_id = cat.id
		LEFT JOIN command_tags ct ON c.id = ct.command_id
		WHERE 1=1
	`
	var args []interface{}

	if filter.SearchText != "" {
		query += " AND (c.cmd_text LIKE ? OR c.description LIKE ?)"
		like := "%" + filter.SearchText + "%"
		args = append(args, like, like)
	}
	if filter.CategoryID != nil {
		query += " AND c.category_id = ?"
		args = append(args, *filter.CategoryID)
	}
	if filter.TagID != nil {
		query += " AND ct.tag_id = ?"
		args = append(args, *filter.TagID)
	}

	query += " ORDER BY c.updated_at DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var commands []domain.Command
	for rows.Next() {
		var cmd domain.Command
		var catName sql.NullString
		var catID sql.NullInt64
		if err := rows.Scan(&cmd.ID, &cmd.CmdText, &cmd.Description, &catID, &catName, &cmd.CreatedAt, &cmd.UpdatedAt); err != nil {
			return nil, err
		}
		if catID.Valid {
			cmd.CategoryID = &catID.Int64
			cmd.Category = &domain.Category{ID: catID.Int64, Name: catName.String}
		}
		commands = append(commands, cmd)
	}

	// Populate tags (N+1 query for simplicity now, optimize later if needed)
	for i := range commands {
		tags, err := r.getTagsForCommand(ctx, commands[i].ID)
		if err != nil {
			return nil, err
		}
		commands[i].Tags = tags
	}

	return commands, nil
}

func (r *CommandRepository) getTagsForCommand(ctx context.Context, cmdID int64) ([]domain.Tag, error) {
	query := `
		SELECT t.id, t.name 
		FROM tags t
		JOIN command_tags ct ON t.id = ct.tag_id
		WHERE ct.command_id = ?
	`
	rows, err := r.db.QueryContext(ctx, query, cmdID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []domain.Tag
	for rows.Next() {
		var t domain.Tag
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, nil
}

func (r *CommandRepository) AddTag(ctx context.Context, commandID, tagID int64) error {
	_, err := r.db.ExecContext(ctx, "INSERT OR IGNORE INTO command_tags (command_id, tag_id) VALUES (?, ?)", commandID, tagID)
	return err
}

func (r *CommandRepository) RemoveTag(ctx context.Context, commandID, tagID int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM command_tags WHERE command_id = ? AND tag_id = ?", commandID, tagID)
	return err
}
