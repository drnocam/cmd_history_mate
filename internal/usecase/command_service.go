package usecase

import (
	"cmd-history-mate/internal/domain"
	"context"
)

type CommandService struct {
	repo domain.CommandRepository
}

func NewCommandService(repo domain.CommandRepository) *CommandService {
	return &CommandService{repo: repo}
}

func (s *CommandService) Create(ctx context.Context, cmd *domain.Command) error {
	return s.repo.Create(ctx, cmd)
}

func (s *CommandService) GetByID(ctx context.Context, id int64) (*domain.Command, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *CommandService) Update(ctx context.Context, cmd *domain.Command) error {
	return s.repo.Update(ctx, cmd)
}

func (s *CommandService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *CommandService) List(ctx context.Context, filter domain.CommandFilter) ([]domain.Command, error) {
	return s.repo.List(ctx, filter)
}

func (s *CommandService) AddTag(ctx context.Context, cmdID, tagID int64) error {
	return s.repo.AddTag(ctx, cmdID, tagID)
}

func (s *CommandService) RemoveTag(ctx context.Context, cmdID, tagID int64) error {
	return s.repo.RemoveTag(ctx, cmdID, tagID)
}
