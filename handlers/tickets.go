package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"cinema-service/db"
	"cinema-service/models"
	"cinema-service/service"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func BookTicketHandler(w http.ResponseWriter, r *http.Request) {
    var input struct {
        MovieID    string `json:"movie_id"`
        SeatNumber string `json:"seat_number"`
    }

    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "Yêu cầu không hợp lệ", http.StatusBadRequest)
        return
    }

    movieID, err := primitive.ObjectIDFromHex(input.MovieID)
    if err != nil {
        http.Error(w, "movie_id không đúng định dạng", http.StatusBadRequest)
        return
    }

    if strings.TrimSpace(input.SeatNumber) == "" {
        http.Error(w, "seat_number yêu cầu", http.StatusBadRequest)
        return
    }

    var movie models.Movie
    if err := db.MovieColl.FindOne(r.Context(), bson.M{"_id": movieID}).Decode(&movie); err != nil {
        if err == mongo.ErrNoDocuments {
            http.Error(w, "Phim không tìm thấy", http.StatusNotFound)
            return
        }
        http.Error(w, "Lỗi tìm phim", http.StatusInternalServerError)
        return
    }

    claims, ok := r.Context().Value("user").(*models.Claims)
    if !ok {
        http.Error(w, "Token người dùng không hợp lệ", http.StatusUnauthorized)
        return
    }

    userID, err := primitive.ObjectIDFromHex(claims.UserID)
    if err != nil {
        http.Error(w, "Token user id không hợp lệ", http.StatusUnauthorized)
        return
    }

    var user models.User
    if err := db.UserColl.FindOne(r.Context(), bson.M{"_id": userID}).Decode(&user); err != nil {
        http.Error(w, "Người dùng không tìm thấy", http.StatusUnauthorized)
        return
    }

    okAge, msg := service.CheckAgeAllowed(movie.AgeCategory, user.DateOfBirth)
    if !okAge {
        http.Error(w, msg, http.StatusForbidden)
        return
    }

    count, err := db.TicketColl.CountDocuments(r.Context(), bson.M{"movie_id": movieID, "seat_number": input.SeatNumber})
    if err != nil {
        http.Error(w, "Lỗi xác thực ghế", http.StatusInternalServerError)
        return
    }
    if count > 0 {
        http.Error(w, "Ghế đã được đặt", http.StatusBadRequest)
        return
    }

    if movie.AvailableSeats <= 0 {
        http.Error(w, "Rạp đã full", http.StatusBadRequest)
        return
    }

    updateRes, err := db.MovieColl.UpdateOne(r.Context(), bson.M{"_id": movieID, "available_seats": bson.M{"$gt": 0}}, bson.M{"$inc": bson.M{"available_seats": -1}})
    if err != nil {
        http.Error(w, "Lỗi cập nhật ghế", http.StatusInternalServerError)
        return
    }
    if updateRes.ModifiedCount == 0 {
        http.Error(w, "Rạp đã full", http.StatusBadRequest)
        return
    }

    ticket := models.Ticket{
        MovieID:    movieID,
        UserID:     userID,
        SeatNumber: input.SeatNumber,
        CreatedAt:  time.Now(),
    }

    res2, err := db.TicketColl.InsertOne(r.Context(), ticket)
    if err != nil {
        _, _ = db.MovieColl.UpdateOne(r.Context(), bson.M{"_id": movieID}, bson.M{"$inc": bson.M{"available_seats": 1}})
        http.Error(w, "Lỗi đặt vé", http.StatusInternalServerError)
        return
    }

    ticket.ID = res2.InsertedID.(primitive.ObjectID)
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    _ = json.NewEncoder(w).Encode(ticket)
}
