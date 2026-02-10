package books

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Service interface {
	Get(c *gin.Context)
	GetAll(c *gin.Context)
	Create(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type service struct {
	db *sql.DB
	Service
}

func NewService(db *sql.DB) Service {
	db.Exec(
		`
CREATE TABLE IF NOT EXISTS books (
        id SERIAL PRIMARY KEY,
        title TEXT NOT NULL,
        author TEXT NOT NULL,
        year INTEGER NOT NULL,
        isbn TEXT UNIQUE
    );`,
	)
	return &service{db: db}

}

// Get godoc
// @Summary      Show a book
// @Description  Get a single book by ID
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Book ID"
// @Success      200  {object}  Book
// @Failure      404  {object}  map[string]string
// @Router       /books/{id} [get]
func (s *service) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Id must be integer",
		},
		)
		return
	}
	book, berr := GetBooks(s.db, BookID{Id: int32(id)})

	if berr != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": berr.Error(),
		},
		)
		return
	}

	json.Marshal(book)

	c.JSON(
		http.StatusOK, book,
	)
}

// GetAll godoc
// @Summary      List books
// @Description  Get all books currently in the store
// @Tags         books
// @Produce      json
// @Success      200  {array}   Book
// @Failure      500  {object}  map[string]string
// @Router       /books [get]
func (s *service) GetAll(c *gin.Context) {
	books, err := GetAllBooks(s.db)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		},
		)
		return
	}

	c.JSON(http.StatusOK, books)
}

// Create godoc
// @Summary      Add a book
// @Description  Create a new book record
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        book  body      Book  true  "Add book"
// @Success      201   {object}  Book
// @Failure      400   {object}  map[string]string
// @Router       /books [post]
func (s *service) Create(c *gin.Context) {
	var book Book
	err := c.ShouldBindJSON(&book)

	if err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "Invalid structure passed",
			},
		)
		return
	}
	fmt.Printf("The book details %v\n", book)
	fmt.Print(c.Keys)
	created, c_err := PostBook(s.db, book.toBookRequiredFields())

	if c_err != nil {
		c.JSON(
			http.StatusInternalServerError, gin.H{
				"error": c_err.Error(),
			},
		)
		return
	}

	c.JSON(http.StatusCreated, created)
}

// Update godoc
// @Summary      Update a book
// @Description  Update specific fields of an existing book
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id    path      int                 true  "Book ID"
// @Param        book  body      BookRequiredFields  true  "Update fields"
// @Success      200   {object}  Book
// @Failure      400   {object}  map[string]string
// @Router       /books/{id} [patch]
func (s *service) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Id must be integer",
		},
		)
		return
	}

	var book Book
	err = c.ShouldBindJSON(&book)
	fmt.Print(book)
	if err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "Invalid structure passed",
			},
		)
		return
	}

	updated_err := UpdateBook(s.db, BookID{Id: int32(id)}, book.toBookRequiredFields())

	if updated_err != nil {
		c.JSON(
			http.StatusNotFound, gin.H{
				"error": updated_err.Error(),
			},
		)
		return
	}

	c.Status(http.StatusOK)
}

// Delete godoc
// @Summary      Delete a book
// @Description  Remove a book from the store by ID
// @Tags         books
// @Param        id   path      int  true  "Book ID"
// @Success      204  "No Content"
// @Failure      404  {object}  map[string]string
// @Router       /books/{id} [delete]
func (s *service) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Id must be integer",
		},
		)
		return
	}

	err = DeleteBook(s.db, BookID{Id: int32(id)})

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		},
		)
		return
	}
	c.JSON(http.StatusNoContent, gin.H{"message": "Book Deleted"})
}
