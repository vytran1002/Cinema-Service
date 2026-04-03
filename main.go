package main

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "os"

    "cinema-service/db"
    "cinema-service/handlers"
    "cinema-service/middleware"
    "github.com/gorilla/mux"
)

func main() {
    jwtSecret := os.Getenv("JWT_SECRET")
    if jwtSecret == "" {
        jwtSecret = "cinema_secret"
    }

    adminCode := os.Getenv("ADMIN_CODE")
    if adminCode == "" {
        adminCode = "admin123"
    }

    mongoURI := os.Getenv("MONGO_URI")
    if mongoURI == "" {
        mongoURI = "mongodb://localhost:27017"
    }

    if err := db.Init(context.Background(), mongoURI, "cinema"); err != nil {
        log.Fatalf("Không thể kết nối MongoDB: %v", err)
    }

    router := mux.NewRouter()

    router.HandleFunc("/register", handlers.RegisterHandler(adminCode, jwtSecret)).Methods("POST")
    router.HandleFunc("/login", handlers.LoginHandler(jwtSecret)).Methods("POST")

    auth := middleware.AuthMiddleware(jwtSecret)
    customer := middleware.RoleMiddleware("customer")
    admin := middleware.RoleMiddleware("admin")

    router.Handle("/movies", auth(http.HandlerFunc(handlers.GetMoviesHandler))).Methods("GET")
    router.Handle("/movies", auth(admin(http.HandlerFunc(handlers.CreateMovieHandler)))).Methods("POST")
    router.Handle("/movies/{id}", auth(admin(http.HandlerFunc(handlers.UpdateMovieHandler)))).Methods("PUT")
    router.Handle("/movies/{id}", auth(admin(http.HandlerFunc(handlers.DeleteMovieHandler)))).Methods("DELETE")

    router.Handle("/tickets", auth(customer(http.HandlerFunc(handlers.BookTicketHandler)))).Methods("POST")

    fmt.Println("API Cinema Service chạy tại :9999")
    log.Fatal(http.ListenAndServe(":9999", router))
    }
