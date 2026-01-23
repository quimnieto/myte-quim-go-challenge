package category

import "context"

type Service struct {
	repository Repository
}

func NewService(r Repository) *Service {
	return &Service{
		repository: r,
	}
}

func (s *Service) Get(ctx context.Context, id uint) (*Category, error) {
	cat, err := s.repository.Find(ctx, id)
	if err != nil || cat == nil {
		return cat, err
	}

	return cat, nil
}

func (s *Service) GetByCode(ctx context.Context, code string) (*Category, error) {
	cat, err := s.repository.FindByCode(ctx, code)
	if err != nil || cat == nil {
		return cat, err
	}

	return cat, nil
}
