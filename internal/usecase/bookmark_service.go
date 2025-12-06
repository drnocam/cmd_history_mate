package usecase

import (
	"cmd-history-mate/internal/domain"
	"context"
)

type BookmarkService struct {
	repo domain.BookmarkRepository
}

func NewBookmarkService(repo domain.BookmarkRepository) *BookmarkService {
	return &BookmarkService{repo: repo}
}

func (s *BookmarkService) Add(ctx context.Context, path, name string) (*domain.Bookmark, error) {
	b := &domain.Bookmark{Path: path, Name: name}
	if err := s.repo.Create(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *BookmarkService) List(ctx context.Context) ([]domain.Bookmark, error) {
	return s.repo.List(ctx)
}

func (s *BookmarkService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *BookmarkService) GetByPath(ctx context.Context, path string) (*domain.Bookmark, error) {
	return s.repo.GetByPath(ctx, path)
}

func (s *BookmarkService) DeleteByPath(ctx context.Context, path string) error {
	return s.repo.DeleteByPath(ctx, path)
}
