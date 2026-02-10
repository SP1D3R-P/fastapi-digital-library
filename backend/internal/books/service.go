package books

import (
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/lib/pq"
)

type Book struct {
	Id     int32  `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int32  `json:"year"`
	// International Standard Book Number [https://en.wikipedia.org/wiki/ISBN]
	ISBN string `json:"isbn"`
}

type BookRequiredFields struct {
	Title  *string `json:"title"`
	Author *string `json:"author"`
	Year   *int32  `json:"year"`
	ISBN   *string `json:"isbn"`
}

type BookID struct {
	Id int32 `json:"id"`
}

const (
	MAX_YEAR = int32(2026)
	MIN_YEAR = int32(1000)
)

func (book BookRequiredFields) validBook() error {
	if book.Year != nil && (*book.Year < MIN_YEAR || *book.Year > MAX_YEAR) {
		return errors.New("Year Must be between 1000 and 2026")
	}
	if book.ISBN != nil && (len(*book.ISBN) != 10 && len(*book.ISBN) != 13) {
		return errors.New("ISBN lenght must be 10 or 13")
	}
	if book.Title != nil && *book.Title == "" {
		return errors.New("Title Can't be Empty")
	}
	return nil
}

func (book Book) toBookRequiredFields() BookRequiredFields {
	year := &book.Year
	title := &book.Title
	author := &book.Author
	isbn := &book.ISBN

	if book.Year == 0 {
		year = nil
	}
	if book.Title == "" {
		title = nil
	}
	if book.Author == "" {
		author = nil
	}
	if book.ISBN == "" {
		isbn = nil
	}

	return BookRequiredFields{
		Year:   year,
		Title:  title,
		Author: author,
		ISBN:   isbn,
	}
}

func (book BookRequiredFields) toBook(id BookID) Book {
	year := int32(0)
	title := ""
	author := ""
	isbn := ""

	if book.Year == nil {
		year = *book.Year
	}
	if book.Title == nil {
		title = *book.Title
	}
	if book.Author == nil {
		author = *book.Author
	}
	if book.ISBN == nil {
		isbn = *book.ISBN
	}

	return Book{
		Id:     id.Id,
		Year:   year,
		Title:  title,
		Author: author,
		ISBN:   isbn,
	}
}

func GetAllBooks(db *sql.DB) ([]Book, error) {
	rows, err := db.Query(`SELECT id,title,author,year,isbn from books;`)

	if err != nil {
		return nil, err
	}

	var books []Book

	for rows.Next() {
		var book Book
		err := rows.Scan(&book.Id, &book.Title, &book.Author, &book.Year, &book.ISBN)

		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}
	return books, nil
}

func GetBooks(db *sql.DB, id BookID) (Book, error) {
	var book Book

	row := db.QueryRow(`SELECT id,title,author,year,isbn FROM books WHERE id = $1;`, id.Id)
	err := row.Scan(&book.Id, &book.Title, &book.Author, &book.Year, &book.ISBN)

	if err != nil {
		return Book{}, err
	}

	return book, err

}

func PostBook(db *sql.DB, buffBook BookRequiredFields) (Book, error) {
	fmt.Println(buffBook)
	if err := buffBook.validBook(); err != nil {
		return Book{}, err
	}
	row := db.QueryRow(`INSERT INTO books (title,author,year,isbn) VALUES ($1 , $2 , $3 , $4) RETURNING id;`,
		*buffBook.Title,
		*buffBook.Author,
		*buffBook.Year,
		*buffBook.ISBN,
	)

	var id BookID
	err := row.Scan(&id.Id)

	if err != nil {
		return Book{}, err
	}

	return buffBook.toBook(id), nil
}

func UpdateBook(db *sql.DB, id BookID, buffBook BookRequiredFields) error {

	if err := buffBook.validBook(); err != nil {
		return err
	}

	statement := ""
	var args []interface{}
	args = append(args, id.Id)
	var pos int32 = 2
	if buffBook.Author != nil {
		statement += fmt.Sprintf("author = $%d ", pos)
		args = append(args, *buffBook.Author)
		pos += 1
	}
	if buffBook.ISBN != nil {
		if pos > 2 {
			statement += ","
		}
		statement += fmt.Sprintf("isbn = $%d ", pos)
		args = append(args, *buffBook.ISBN)
		pos += 1
	}
	if buffBook.Year != nil {
		if pos > 2 {
			statement += ","
		}
		statement += fmt.Sprintf("year = $%d ", pos)
		args = append(args, *buffBook.Year)
		pos += 1
	}
	if buffBook.Title != nil {
		if pos > 2 {
			statement += ","
		}
		statement += fmt.Sprintf("title = $%d ", pos)
		args = append(args, *buffBook.Title)
		pos += 1
	}
	res, err := db.Exec(fmt.Sprintf(`UPDATE books SET %s WHERE id = $1`, statement), args...)

	if err != nil {
		return err
	}

	if effected, err := res.RowsAffected(); err != nil || effected == 0 {
		return errors.New("Could Not Update as no such Id exists.")
	}

	return nil
}

func DeleteBook(db *sql.DB, id BookID) error {
	res, err := db.Exec(`DELETE FROM books WHERE id = $1`, id.Id)

	if err != nil {
		return err
	}

	if effected, err := res.RowsAffected(); err != nil || effected == 0 {
		return fmt.Errorf("No book found for the given id %d", id.Id)
	}

	return nil
}
