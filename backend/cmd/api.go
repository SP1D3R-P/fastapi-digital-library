package main

import (
	"database/sql"
	"fmt"

	"log"
	"time"

	"github.com/SP1D3R-P/digital-library/backend/internal/books"
	docs "github.com/SP1D3R-P/digital-library/docs"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Application struct {
	config Config
	db     *sql.DB
}

type Config struct {
	db         DBConfig
	host       string
	port       string
	driverName string
}

type DBConfig struct {
	dbn string
}

func NewApplication(c Config) Application {
	db, err := sql.Open(c.driverName, c.db.dbn)
	if err != nil {
		log.Fatalf("Can't Open Database %v\n", err)
		return Application{} // UNREACHABLE
	}
	return Application{
		config: c,
		db:     db,
	}
}

func (app *Application) Close() {
	app.db.Close()
}

func validHeader() gin.HandlerFunc {

	return func(ctx *gin.Context) {
		userAgent := ctx.GetHeader("User-Agent")
		log.Printf("[LOG] Request received from: %s", userAgent)
	}

}

func logger() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		t := time.Now()
		ctx.Next()
		latency := time.Since(t)
		ctx.Writer.Header().Set("X-Process-Time", latency.String())
	}
}

func (app *Application) mound() *gin.Engine {

	r := gin.New()

	r.Use(logger())
	r.Use(validHeader())

	s := books.NewService(app.db)
	docs.SwaggerInfo.BasePath = "/Library"

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	l := r.Group("Library")

	{
		l.GET("/books/:id", s.Get)
		l.GET("/books/", s.GetAll)
		l.POST("/books/", s.Create)
		l.PUT("/books/:id", s.Update)
		l.DELETE("/books/:id", s.Delete)
	}

	return r
}

func (app *Application) run(e *gin.Engine) error {
	return e.Run(fmt.Sprintf("%s:%s", app.config.host, app.config.port))
}
