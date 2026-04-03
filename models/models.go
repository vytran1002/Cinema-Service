package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User defines an account in the system.
type User struct {
    ID          primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    Email       string             `bson:"email" json:"email"`
    Password    string             `bson:"password" json:"-"`
    Role        string             `bson:"role" json:"role"`
    DateOfBirth time.Time          `bson:"date_of_birth" json:"date_of_birth"`
}

// Movie defines a movie screening info.
type Movie struct {
    ID             primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    Title          string             `bson:"title" json:"title"`
    AgeCategory    string             `bson:"age_category" json:"age_category"`
    Duration       int                `bson:"duration" json:"duration"`
    Showtime       time.Time          `bson:"showtime" json:"showtime"`
    TotalSeats     int                `bson:"total_seats" json:"total_seats"`
    AvailableSeats int                `bson:"available_seats" json:"available_seats"`
}

// Ticket defines a ticket booking.
type Ticket struct {
    ID         primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    MovieID    primitive.ObjectID `bson:"movie_id" json:"movie_id"`
    UserID     primitive.ObjectID `bson:"user_id" json:"user_id"`
    SeatNumber string             `bson:"seat_number" json:"seat_number"`
    CreatedAt  time.Time          `bson:"created_at" json:"created_at"`
}

// Claims stored in JWT token.
type Claims struct {
    UserID string `json:"user_id"`
    Email  string `json:"email"`
    Role   string `json:"role"`
    jwt.RegisteredClaims
}
