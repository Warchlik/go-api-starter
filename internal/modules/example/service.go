package example

import "context"

type Example struct {
	ID    int64  `json:"id" db:"id"`
	Name  string `json:"name" db:"name"`
	Email string `json:"email" db:"email"`
}

type CreateInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UpdateInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) List(ctx context.Context) ([]Example, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) ByID(ctx context.Context, id int64) (Example, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, data CreateInput) (Example, error) {
	return s.repo.Create(ctx, data)
}

func (s *Service) Update(ctx context.Context, id int64, data UpdateInput) (Example, error) {
	return s.repo.Update(ctx, id, data)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
