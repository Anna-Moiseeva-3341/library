package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Anna-Moiseeva-3341/library/internal/domain"
	"github.com/Anna-Moiseeva-3341/library/internal/service/liberrors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookRepository struct {
	conn *pgxpool.Pool
}

func NewBookRepository(conn *pgxpool.Pool) *BookRepository {
	return &BookRepository{
		conn: conn,
	}
}

func ConnectToDb(ctx context.Context, url string) (*pgxpool.Pool, error) {
	connection, err := pgxpool.New(ctx, url)
	if err != nil {
		connection.Close()
		return nil, err
	}

	return connection, connection.Ping(ctx)
}

func (r *BookRepository) AddBook(ctx context.Context, b domain.BookModel) error {
	query := `
		INSERT INTO books (id, name, author, num_pages, is_read, added_at, read_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7);
	`

	_, err := r.conn.Exec(ctx, query, b.Id, b.Name, b.Author, b.NumPages, b.IsRead, b.AddedAt, b.ReadAt)
	return err
}

func (r *BookRepository) GetBook(ctx context.Context, id uuid.UUID) (domain.BookModel, error) {
	query := `
		SELECT id, name, author, num_pages, is_read, added_at, read_at
		FROM books 
		WHERE id = $1;
	`

	row := r.conn.QueryRow(ctx, query, id)
	book := domain.BookModel{}

	err := row.Scan(
		&book.Id,
		&book.Name,
		&book.Author,
		&book.NumPages,
		&book.IsRead,
		&book.AddedAt,
		&book.ReadAt,
	)

	if err != nil {
		return domain.BookModel{}, err
	}

	return book, nil
}

func (r *BookRepository) ListBooks(ctx context.Context, author *string, read *bool) ([]domain.BookModel, error) {
	res := make([]domain.BookModel, 0)
	argCnt := 0
	args := make([]interface{}, 0)

	query := `
		SELECT id, name, author, num_pages, is_read, added_at, read_at
		FROM books
		WHERE 1=1
	`

	if author != nil {
		argCnt++
		query += fmt.Sprintf(" AND author = $%v", argCnt)
		args = append(args, *author)
	}

	if read != nil {
		argCnt++
		query += fmt.Sprintf(" AND is_read = $%v", argCnt)
		args = append(args, *read)
	}

	rows, err := r.conn.Query(ctx, query, args...)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		book := domain.BookModel{}

		err := rows.Scan(
			&book.Id,
			&book.Name,
			&book.Author,
			&book.NumPages,
			&book.IsRead,
			&book.AddedAt,
			&book.ReadAt,
		)

		if err != nil {
			return nil, err
		}

		res = append(res, book)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (r *BookRepository) MarkRead(ctx context.Context, id uuid.UUID, read bool) (domain.BookModel, error) {
	var (
		row  pgx.Row
		book domain.BookModel
	)

	query := `
		UPDATE books
		SET is_read = $1, read_at = $2
		WHERE id = $3
		RETURNING id, name, author, num_pages, is_read, added_at, read_at;
	`

	if read {
		timestamp := time.Now()
		row = r.conn.QueryRow(ctx, query, read, &timestamp, id)
	} else {
		row = r.conn.QueryRow(ctx, query, read, nil, id)
	}

	err := row.Scan(
		&book.Id,
		&book.Name,
		&book.Author,
		&book.NumPages,
		&book.IsRead,
		&book.AddedAt,
		&book.ReadAt,
	)

	if err != nil {
		return domain.BookModel{}, err
	}

	return book, err
}

func (r *BookRepository) DeleteBook(ctx context.Context, id uuid.UUID) error {
	query := `
		DELETE FROM books 
		WHERE id = $1;
	`

	tag, err := r.conn.Exec(ctx, query, id)
	if err == nil && tag.RowsAffected() == 0 {
		return liberrors.BookNotFound
	}

	return err
}
