package repository

import (
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/models"
	"database/sql"
)

type BookRepository struct {
	DB *sql.DB
}

func (r *BookRepository) CreateBook(
	book models.Book,
) error {
	_, err := r.DB.Exec(`
		INSERT INTO books(
			title,
			author,
			price,
			stock
		)
		VALUES (?,?,?,?)
	`,
		book.Title,
		book.Author,
		book.Price,
		book.Stock,
	)

	return err
}

func (r *BookRepository) GetBooks() (
	[]models.Book,
	error,
){
	rows, err := r.DB.Query(`
		SELECT
			id,
			title,
			author,
			price,
			stock
		FROM books
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var books []models.Book

	for rows.Next() {
		var book models.Book

		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.Price,
			&book.Stock,
		)

		if err != nil {
			return nil, err
		}

		books = append(books, book)
	}

	return books, nil
}

func (r *BookRepository) GetBookByID(
	id string,
) (*models.Book, error) {
	row := r.DB.QueryRow(`
		SELECT 
			id,
			title,
			author,
			price,
			stock
		FROM books
		WHERE id = ?
	`, id)

	var book models.Book

	err := row.Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.Price,
		&book.Stock,
	)

	if err != nil {
		return nil, err
	}

	return &book, nil
}

func (r *BookRepository) UpdateBook(
	id string,
	book models.Book,
) error {
	_, err := r.DB.Exec(`
		UPDATE books
		SET 
			title = ?,
			author = ?,
			price = ?,
			stock = ?
		WHERE id = ?
	`,
		book.Title,
		book.Author,
		book.Price,
		book.Stock,
		id,
	)
	return err
}

func (r *BookRepository) DeleteBook(
	id string,
) error {
	_, err := r.DB.Exec(`
		DELETE FROM books
		WHERE id = ?
	`, id)

	if err != nil {
		return err
	}

	return nil
}
