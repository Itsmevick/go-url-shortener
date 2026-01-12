// internal/url/service.go
package url

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
)

type Service struct{
	repository Repository
}

func NewService(repo Repository) *Service{
	return &Service{
		repository: repo,
	}
}

func (s *Service) validateURL(urlString string) error {
	if urlString == ""{
		return errors.New("url cannot be empty")
	}
	parsedURL, err := url.Parse(urlString)
	if err != nil{
		return fmt.Errorf("invalid url format: %w", err)
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return errors.New("url must be http or https")
	}
	if parsedURL.Host == "" {
		return errors.New("url must have a host")
	}
	return nil
}

func (s *Service) generateCode() (string, error){
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
        return "", fmt.Errorf("failed to generate random bytes: %w", err)
    }
	code := base64.URLEncoding.EncodeToString(b)
	return code[:8], nil
}

func (s *Service) generateUniqueCode(ctx context.Context) (string, error) {
    maxAttempts := 5
    for i := 0; i < maxAttempts; i++ {
        code, err := s.generateCode()
        if err != nil {
            return "", fmt.Errorf("failed to generate code: %w", err)
        }
        _, err = s.repository.FindByCode(ctx, code)
        if err != nil {
			     if errors.Is(err, ErrURLNotFound) {
                return code, nil
            }
            return "", fmt.Errorf("repository error: %w", err)
        }

    }

    return "", errors.New("failed to generate unique code after max attempts")
}

func (s *Service) Create(ctx context.Context, originalURL string) (URL, error){
	if err := s.validateURL(originalURL); err !=nil{
		return URL{}, fmt.Errorf("invalid url: %w", err)
	}
	code, err := s.generateUniqueCode(ctx)
	if err != nil {
		return URL{}, fmt.Errorf("failed to generate unique code: %w", err)
	}
	newURL := URL{
		ID: uuid.New(),
		PublicShortCode: code,
		OriginalURL: originalURL,
		CreatedAt: time.Now(),
		VisitCount: 0,
	}

	if err:= s.repository.Save(ctx, newURL); err != nil{
		return URL{}, fmt.Errorf("failed to save URL: %w", err)
	}

	return newURL, nil
}

func (s *Service) Resolve(ctx context.Context, code string) (URL, error){
	if code == ""{
		return URL{}, ErrEmptyCode
	}

	url, err := s.repository.FindByCode(ctx, code)

	if err != nil {
		return URL{}, fmt.Errorf("url not found: %w", err)
	}

	return url, nil
}

func (s *Service) List(ctx context.Context)([]URL, error){
	urls, err := s.repository.FindAll(ctx)
	if err!= nil{
		return []URL{}, fmt.Errorf("failed to retrieve urls: %w", err)
	}
	return urls, nil
}

func (s *Service) Delete(ctx context.Context, code string) error{
	if code == ""{
		return ErrEmptyCode
	}
	_, err := s.repository.FindByCode(ctx, code)
	if err != nil {
		return fmt.Errorf("url not found: %w", err)
	}
	if err:=s.repository.Delete(ctx, code); err != nil{
		return fmt.Errorf("failed to delete url: %w", err)
	}
	return nil
}

func (s *Service) TrackVisit(ctx context.Context, code string) error{
	if code == ""{
		return ErrEmptyCode
	}
	if err := s.repository.IncrementVisit(ctx, code); err != nil{
		return fmt.Errorf("unable to track url visits: %w", err)
	}
	return nil
}