package dto

import (
	"errors"
	"fmt"
	"time"
)

type BookToAdd struct {
	Name     string `json:"name"`
	Author   string `json:"author"`
	NumPages int    `json:"num_pages"`
}

func (b BookToAdd) ValidateBook() error {
	if b.Name == "" {
		return errors.New("name is required")
	}

	if b.Author == "" {
		return errors.New("author is required")
	}

	if b.NumPages == 0 {
		return errors.New("num pages must be > 0")
	}

	return nil
}

type errInHttp struct {
	Text string    `json:"text"`
	Time time.Time `json:"time"`
}

func CreateHttpErr(text string) errInHttp {
	return errInHttp{
		Text: text,
		Time: time.Now(),
	}
}

func (e errInHttp) StringErr() string {
	return e.Text + fmt.Sprintf(" %v", e.Time)
}

type ReadBook struct {
	Read bool `json:"read"`
}
