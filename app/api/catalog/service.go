package catalog

type repository interface {
	FindAll() ([]Product, error)
}

type Service struct {
	repository repository
}

func NewService(r repository) *Service {
	return &Service{
		repository: r,
	}
}

func (s *Service) FindAll() ([]Product, error) {
	return s.repository.FindAll()
}