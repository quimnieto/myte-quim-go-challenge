package category

type CategoryListResponse struct {
	Categories []CategoryResponse `json:"categories"`
}

type CategoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
