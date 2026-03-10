package transport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	b "github.com/Anna-Moiseeva-3341/library/internal/service/book"
	"github.com/Anna-Moiseeva-3341/library/internal/service/liberrors"
	dto "github.com/Anna-Moiseeva-3341/library/internal/transport/dto"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Handler struct {
	service *b.Service
	logger  *zap.Logger
}

func NewHandler(s *b.Service, logger *zap.Logger) *Handler {
	return &Handler{
		service: s,
		logger:  logger,
	}
}

func (h *Handler) ErrResponse(w http.ResponseWriter, code int, text string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	err := json.NewEncoder(w).Encode(dto.CreateHttpErr(text))
	if err != nil {
		h.logger.Error("failed to write error response", zap.Error(err))
	}
}

// book info: r.Body (JSON)
func (h *Handler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	bookDTO := dto.BookToAdd{}
	err := json.NewDecoder(r.Body).Decode(&bookDTO)

	if err != nil {
		h.logger.Error("incorect book JSON format", zap.Error(err))
		h.ErrResponse(w, http.StatusBadRequest, "incorrect book JSON format")
		return
	}

	if err := bookDTO.ValidateBook(); err != nil {
		h.logger.Error("incorrect book JSON format", zap.Error(err))
		h.ErrResponse(w, http.StatusBadRequest, "incorrect book JSON format")
		return
	}

	newBook, err := h.service.CreateNewBook(r.Context(), bookDTO.Name, bookDTO.Author, bookDTO.NumPages)
	if err != nil {
		h.logger.Error("failed to add book", zap.Error(err))
		h.ErrResponse(w, http.StatusInternalServerError, "failed to add book")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(newBook)
	if err != nil {
		h.logger.Error("failed to encode JSON", zap.Error(err))
		return
	}
}

// book id: req path {id}
func (h *Handler) HandleChangeIsRead(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	read := dto.ReadBook{}

	id, err := uuid.Parse(idStr)
	if err != nil {
		h.logger.Error("incorrect id format", zap.Error(err))
		h.ErrResponse(w, http.StatusBadRequest, "incorrect id format")
		return
	}

	err = json.NewDecoder(r.Body).Decode(&read)
	if err != nil {
		h.logger.Error("failed to decode JSON req body", zap.Error(err))
		h.ErrResponse(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	book, err := h.service.MarkRead(r.Context(), id, read.Read)
	if err != nil {
		if errors.Is(err, liberrors.BookNotFound) {
			h.ErrResponse(w, http.StatusNotFound, "book not found")
			return
		}

		h.logger.Error("failed to update book read status", zap.Error(err))
		h.ErrResponse(w, http.StatusNotFound, "failed to update book read status")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(book)
	if err != nil {
		h.logger.Error("failed to encode JSON", zap.Error(err))
		return
	}
}

// book id: req path {id}
func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		h.logger.Error("incorrect id format", zap.Error(err))
		h.ErrResponse(w, http.StatusBadRequest, "incorrect id format")
		return
	}

	book, err := h.service.GetBook(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to get book", zap.Error(err))
		h.ErrResponse(w, http.StatusNotFound, "failed to get book")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(book)
	if err != nil {
		h.logger.Error("failed to encode JSON", zap.Error(err))
		return
	}
}

// filters: query parameters "author", "read"
func (h *Handler) HandleListBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	author := query.Get("author")
	read := query.Get("read")

	var authorPtr *string
	var readPtr *bool

	if author != "" {
		authorPtr = &author
	}

	readBool, err := strconv.ParseBool(read)
	if read != "" && err != nil {
		h.logger.Error("read param must be bool", zap.Error(err))
		h.ErrResponse(w, http.StatusBadRequest, "read param must be bool")
		return
	}

	if read != "" {
		readPtr = &readBool
	}

	books, err := h.service.ListBooks(r.Context(), authorPtr, readPtr)
	if err != nil {
		h.logger.Error("failed to list books", zap.Error(err))
		h.ErrResponse(w, http.StatusInternalServerError, "failed to list books")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(books)
	if err != nil {
		h.logger.Error("failed to encode JSON", zap.Error(err))
		return
	}
}

// book id: req path {id}
func (h *Handler) HandleDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		h.logger.Error("incorrect id format", zap.Error(err))
		h.ErrResponse(w, http.StatusBadRequest, "incorrect id format")
		return
	}

	err = h.service.DeleteBook(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to delete book", zap.Error(err))
		h.ErrResponse(w, http.StatusNotFound, "failed to delete book")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
