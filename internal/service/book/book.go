package book

import (
	"context"
	"time"

	"github.com/Anna-Moiseeva-3341/library/internal/domain"
	"github.com/google/uuid"
)

type BookRepository interface {
	AddBook(context.Context, domain.BookModel) error
	GetBook(context.Context, uuid.UUID) (domain.BookModel, error)
	MarkRead(context.Context, uuid.UUID, bool) (domain.BookModel, error)
	ListBooks(context.Context, *string, *bool) ([]domain.BookModel, error)
	DeleteBook(context.Context, uuid.UUID) error
}

type Service struct {
	repo BookRepository
}

func New(repo BookRepository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateNewBook(ctx context.Context, name, author string, numPages int) (domain.BookModel, error) {
	newBook := domain.BookModel{
		Id:       uuid.New(),
		Name:     name,
		Author:   author,
		NumPages: numPages,
		IsRead:   false,
		AddedAt:  time.Now().UTC(),
		ReadAt:   nil,
	}

	err := s.repo.AddBook(ctx, newBook)
	return newBook, err
}

func (s *Service) GetBook(ctx context.Context, id uuid.UUID) (domain.BookModel, error) {
	return s.repo.GetBook(ctx, id)
}

func (s *Service) MarkRead(ctx context.Context, id uuid.UUID, isRead bool) (domain.BookModel, error) {
	return s.repo.MarkRead(ctx, id, isRead)
}

func (s *Service) ListBooks(ctx context.Context, author *string, isRead *bool) ([]domain.BookModel, error) {
	return s.repo.ListBooks(ctx, author, isRead)
}

func (s *Service) DeleteBook(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteBook(ctx, id)
}
