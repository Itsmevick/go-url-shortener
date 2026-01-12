// internal/url/repository.go
package url

import (
	"context"
)

type Repository interface{
	Save(ctx context.Context, url URL) error
	FindByCode(ctx context.Context, code string)(URL, error)
	FindAll(ctx context.Context)([]URL, error)
	Delete(ctx context.Context, code string) error
	IncrementVisit(ctx context.Context, code string) error
}

