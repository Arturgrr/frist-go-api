package main

import (
	"context"
	"encoding/gob"
	"fmt"
	"http-go/internal/api"
	"net/http"
	"os"
	"time"

	"http-go/internal/services"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	gob.Register(uuid.UUID{})

	if err := godotenv.Load(); err != nil {
		panic(err)
	}

    ctx := context.Background()
    pool, err := pgxpool.New(ctx, fmt.Sprintf("user=%s password=%s host=%s port=%s dbname=%s",
        os.Getenv("GOBID_DB_USER"),
        os.Getenv("GOBID_DB_PASSWORD"),
        os.Getenv("GOBID_DB_HOST"),
        os.Getenv("GOBID_DB_PORT"),
        os.Getenv("GOBID_DB_NAME"),
    ))

	if err != nil {
		panic(err)
	}

	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		panic(err)
	}
	
	s := scs.New()
	s.Store = pgxstore.New(pool)
	s.Lifetime = 24 * time.Hour
	s.Cookie.HttpOnly = true
	s.Cookie.SameSite = http.SameSiteLaxMode

	userService := services.NewUserService(pool)
	productService := services.NewProductService(pool)
	api := api.API{
		Router: chi.NewMux(),
		UserService: userService,
		ProductService: productService,
		Sessions: s,
	}

	api.BindRoutes()

	fmt.Println("Starting server at port :3080")
	if err := http.ListenAndServe("localhost:3080", api.Router); err != nil {
		panic(err)
	}
}