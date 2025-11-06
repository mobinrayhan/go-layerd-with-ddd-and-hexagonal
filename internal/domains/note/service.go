package note

import "context"

type Service struct {
	repo Repository
}

func NewNoteService(repo Repository) *Service {
	return &Service{repo}
}

func (s Service) CreateNote(ctx context.Context, n *Note) {
	s.repo.Create(ctx, n)
}
