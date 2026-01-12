// internal/url/model.go

package url

import (
	"time"

	"github.com/google/uuid"
)
type URL struct{
	ID uuid.UUID
	PublicShortCode string
	OriginalURL string
	CreatedAt time.Time
	VisitCount int
}
