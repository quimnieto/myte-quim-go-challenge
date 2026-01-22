package catalog

import "strconv"

const (
	DefaultOffset = 0
	DefaultLimit  = 10
	MinLimit      = 1
	MaxLimit      = 100
)

type PaginationParams struct {
	Offset int
	Limit  int
}

func ParsePaginationParams(offsetStr, limitStr string) PaginationParams {
	offset := parseIntParam(offsetStr, DefaultOffset)
	if offset < 0 {
		offset = DefaultOffset
	}

	limit := parseIntParam(limitStr, DefaultLimit)
	if limit < MinLimit {
		limit = MinLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	return PaginationParams{
		Offset: offset,
		Limit:  limit,
	}
}

func parseIntParam(value string, defaultValue int) int {
	if value == "" {
		return defaultValue
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return parsed
}