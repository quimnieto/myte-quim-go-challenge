package category

import (
	"errors"
	"strings"
)

type CreateCategoryRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (r *CreateCategoryRequest) Validate() error {
	var errs []error

	r.Code = strings.TrimSpace(r.Code)
	r.Name = strings.TrimSpace(r.Name)

	if r.Name == "" {
		errs = append(errs, errors.New("category name is required"))
	}
	if r.Code == "" {
		errs = append(errs, errors.New("category code is required"))
	}

	return errors.Join(errs...)
}
