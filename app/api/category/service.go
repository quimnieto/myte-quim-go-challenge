package category

type repository interface {
	Find(id uint) (*Category, error)
	FindByCode(code string) (*Category, error)
}

type cache interface {
	Get(id uint) (*Category, error)
	GetByCode(code string) (*Category, error)
	Set(cat Category) error
	SetByCode(code string, cat Category) error
}

type Service struct {
	repository repository
	cache      cache
}

func NewService(r repository, c cache) *Service {
	return &Service{
		repository: r,
		cache:      c,
	}
}

func (s *Service) Get(id uint) (*Category, error) {
	if cat, err := s.cache.Get(id); err == nil && cat != nil {
		return cat, nil
	}

	cat, err := s.repository.Find(id)
	if err != nil || cat == nil {
		return cat, err
	}

	_ = s.cache.Set(*cat)

	return cat, nil
}

func (s *Service) GetByCode(code string) (*Category, error) {
	if cat, err := s.cache.GetByCode(code); err == nil && cat != nil {
		return cat, nil
	}

	cat, err := s.repository.FindByCode(code)
	if err != nil || cat == nil {
		return cat, err
	}

	_ = s.cache.SetByCode(code, *cat)

	return cat, nil
}
