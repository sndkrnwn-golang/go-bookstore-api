package service

import (
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/models"
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/repository"
)

type BookService struct {
	Repo *repository.BookRepository
}

func (s *BookService) CreateBook(
	book models.Book,
) error {
	return s.Repo.CreateBook(book)
}

func (s *BookService) GetBooks() (
	[]models.Book,
	error,
) {
	return s.Repo.GetBooks()
}

func (s *BookService) GetBookByID(
	id string,
) (*models.Book, error) {
	return s.Repo.GetBookByID(id)
}

func (s *BookService) UpdateBook(
	id string,
	book models.Book,
) error {
	return s.Repo.UpdateBook(id, book)
}

func (s *BookService) DeleteBook(
	id string,
) error {
	return s.Repo.DeleteBook(id)
}