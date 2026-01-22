package catalog

type repository interface {
	FindAll(offset, limit int) ([]Product, int, error)
}

type Service struct {
	repository repository
}

func NewService(r repository) *Service {
	return &Service{
		repository: r,
	}
}

func (s *Service) FindAll(offset, limit int) ([]Product, int, error) {
	return s.repository.FindAll(offset, limit)
}