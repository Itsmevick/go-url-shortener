// internal/url/memory_repository.go
package url

import (
	"context"
	"sync"
)


type MemoryRepository struct{
	mu sync.RWMutex
	urls map[string]URL //m
}


func NewMemoryRepository() *MemoryRepository {
    return &MemoryRepository{
        urls: make(map[string]URL),
    }
}

func (r *MemoryRepository) Save(ctx context.Context, url URL) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.urls[url.PublicShortCode] = url
	return nil
}

func (r *MemoryRepository) FindByCode(ctx context.Context, code string)(URL, error){
	r.mu.RLock()
	defer r.mu.RUnlock()
	url, ok := r.urls[code]
	if !ok{
		return URL{}, ErrURLNotFound
	}
	return url, nil
}

func (r *MemoryRepository) FindAll(ctx context.Context)([]URL, error){
	r.mu.RLock()
	defer r.mu.RUnlock()
	urls := make([]URL, 0, len(r.urls))
	for _, url := range r.urls {
		urls = append(urls, url)
	}
	return urls, nil
}

func (r *MemoryRepository) Delete(ctx context.Context, code string) error{
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.urls[code]
	if !ok{
		return ErrURLNotFound
	}
	delete(r.urls, code)
	return nil
}

func (r *MemoryRepository) IncrementVisit(ctx context.Context, code string) error{
	r.mu.Lock()
	defer r.mu.Unlock()
	url, ok := r.urls[code]
	if !ok{
		return ErrURLNotFound
	}
	url.VisitCount += 1 
	r.urls[code] = url
	return nil
}
