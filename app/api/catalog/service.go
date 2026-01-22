package catalog

type repository interface {
	FindAll(filters FilterParams) ([]Product, int, error)
}

type Service struct {
	repository repository
}

func NewService(r repository) *Service {
	return &Service{
		repository: r,
	}
}

func (s *Service) FindAll(filters FilterParams) ([]Product, int, error) {
	return s.repository.FindAll(filters)
}