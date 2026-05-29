package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"gopaste/internal/models"
	"gopaste/internal/repository"
)

const (
	slugAlphabet    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	slugLength      = 8
	viewFlushAt     = 100
	rateLimitPerMin = 10
)

var ErrRateLimited = errors.New("rate limit exceeded")
var ErrNotFound = errors.New("paste not found")
var ErrExpired = errors.New("paste has expired")

type CreateRequest struct {
	Title     string
	Content   string
	Language  string
	Expiry    string
	IsPrivate bool
}

type PasteService interface {
	CreatePaste(ip string, req CreateRequest) (*models.Paste, error)
	GetPaste(slug string) (*models.Paste, error)
	DeletePaste(slug string) error
	CleanupExpired() (int64, error)
}

type pasteService struct {
	repo  repository.PasteRepository
	redis *redis.Client
}

func NewPasteService(repo repository.PasteRepository, rdb *redis.Client) PasteService {
	return &pasteService{repo: repo, redis: rdb}
}

func (s *pasteService) CreatePaste(ip string, req CreateRequest) (*models.Paste, error) {
	if err := s.checkRateLimit(ip); err != nil {
		return nil, err
	}

	slug, err := generateSlug()
	if err != nil {
		return nil, fmt.Errorf("generate slug: %w", err)
	}

	p := &models.Paste{
		ID:        uuid.New(),
		Slug:      slug,
		Title:     req.Title,
		Content:   req.Content,
		Language:  req.Language,
		IsPrivate: req.IsPrivate,
		CreatedAt: time.Now().UTC(),
	}

	if exp := expiryDuration(req.Expiry); exp > 0 {
		t := time.Now().UTC().Add(exp)
		p.ExpiresAt = &t
	}

	if err := s.repo.Create(p); err != nil {
		return nil, fmt.Errorf("create paste: %w", err)
	}
	return p, nil
}

func (s *pasteService) GetPaste(slug string) (*models.Paste, error) {
	ctx := context.Background()
	cacheKey := "paste:" + slug

	// Try cache
	if cached, err := s.redis.Get(ctx, cacheKey).Bytes(); err == nil {
		var p models.Paste
		if err := json.Unmarshal(cached, &p); err == nil {
			if isExpired(&p) {
				s.redis.Del(ctx, cacheKey)
				return nil, ErrExpired
			}
			p.Views += int(s.getRedisViewDelta(ctx, slug))
			go s.incrementView(slug)
			return &p, nil
		}
	}

	// DB fallback
	p, err := s.repo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if isExpired(p) {
		return nil, ErrExpired
	}

	// Cache it
	if data, err := json.Marshal(p); err == nil {
		s.redis.Set(ctx, cacheKey, data, time.Hour)
	}

	p.Views += int(s.getRedisViewDelta(ctx, slug))
	go s.incrementView(slug)
	return p, nil
}

func (s *pasteService) DeletePaste(slug string) error {
	ctx := context.Background()
	s.redis.Del(ctx, "paste:"+slug, "views:"+slug)
	return s.repo.DeleteBySlug(slug)
}

func (s *pasteService) CleanupExpired() (int64, error) {
	return s.repo.DeleteExpired()
}

func (s *pasteService) checkRateLimit(ip string) error {
	ctx := context.Background()
	key := "rl:" + ip
	count, err := s.redis.Incr(ctx, key).Result()
	if err != nil {
		return nil // fail open
	}
	if count == 1 {
		s.redis.Expire(ctx, key, time.Minute)
	}
	if count > rateLimitPerMin {
		return ErrRateLimited
	}
	return nil
}

func (s *pasteService) incrementView(slug string) {
	ctx := context.Background()
	viewKey := "views:" + slug
	count, _ := s.redis.Incr(ctx, viewKey).Result()
	if count >= viewFlushAt {
		s.redis.Del(ctx, viewKey)
		s.repo.IncrementViews(slug, int(count))
		s.redis.Del(ctx, "paste:"+slug) // invalidate cache
	}
}

func (s *pasteService) getRedisViewDelta(ctx context.Context, slug string) int64 {
	v, _ := s.redis.Get(ctx, "views:"+slug).Int64()
	return v
}

func isExpired(p *models.Paste) bool {
	return p.ExpiresAt != nil && p.ExpiresAt.Before(time.Now().UTC())
}

func generateSlug() (string, error) {
	b := make([]byte, slugLength)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(slugAlphabet))))
		if err != nil {
			return "", err
		}
		b[i] = slugAlphabet[n.Int64()]
	}
	return string(b), nil
}

func expiryDuration(s string) time.Duration {
	switch s {
	case "1h":
		return time.Hour
	case "1d":
		return 24 * time.Hour
	case "7d":
		return 7 * 24 * time.Hour
	default:
		return 0
	}
}

// StatusCode returns the HTTP status for known service errors.
func StatusCode(err error) int {
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrExpired):
		return http.StatusNotFound
	case errors.Is(err, ErrRateLimited):
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}
