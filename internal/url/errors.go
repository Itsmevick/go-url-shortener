// internal/url/errors.go
package url

import "errors"

var (
	ErrURLNotFound = errors.New("URL not found")
	ErrInvalidURL  = errors.New("invalid URL")
	ErrEmptyCode   = errors.New("code cannot be empty")
)