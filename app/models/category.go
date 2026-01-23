package models

import "errors"

var (
	ErrNameRequired = errors.New("category name is required")
	ErrCodeRequired = errors.New("category code is required")
)

type Category struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"uniqueIndex;not null"`
	Name string `gorm:"not null"`
}

func (Category) TableName() string {
	return "categories"
}

func NewCategory(code, name string) (*Category, error) {
	if err := isComplete(code, name); err != nil {
		return nil, err
	}
	return &Category{Code: code, Name: name}, nil
}

func isComplete(code, name string) error {
	var errs []error
	if name == "" {
		errs = append(errs, ErrNameRequired)
	}
	if code == "" {
		errs = append(errs, ErrCodeRequired)
	}
	return errors.Join(errs...)
}
