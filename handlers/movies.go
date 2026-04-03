package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"cinema-service/db"
	"cinema-service/models"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetMoviesHandler(w http.ResponseWriter, r *http.Request) {
    cursor, err := db.MovieColl.Find(r.Context(), bson.M{})
    if err != nil {
        http.Error(w, "Lỗi lấy phim", http.StatusInternalServerError)
        return
    }
    defer cursor.Close(r.Context())

    var list []models.Movie
    if err := cursor.All(r.Context(), &list); err != nil {
        http.Error(w, "Lỗi đọc phim", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(list)
}

func CreateMovieHandler(w http.ResponseWriter, r *http.Request) {
    var input struct {
        Title       string `json:"title"`
        AgeCategory string `json:"age"`
        Duration    int    `json:"duration"`
        Showtime    string `json:"showtime"`
        TotalSeats  int    `json:"total_seats"`
    }

    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "Yêu cầu không hợp lệ", http.StatusBadRequest)
        return
    }

    if strings.TrimSpace(input.Title) == "" || strings.TrimSpace(input.AgeCategory) == "" || input.Duration <= 0 || strings.TrimSpace(input.Showtime) == "" || input.TotalSeats <= 0 {
        http.Error(w, "Thiếu dữ liệu phim hợp lệ", http.StatusBadRequest)
        return
    }

    showtime, err := time.Parse(time.RFC3339, input.Showtime)
    if err != nil {
        http.Error(w, "showtime phải là định dạng RFC3339", http.StatusBadRequest)
        return
    }

    cat := strings.ToLower(input.AgeCategory)
    if cat != "p" && cat != "k" && cat != "t13" && cat != "t16" && cat != "t18" {
        http.Error(w, "age phải thuộc [p, k, t13, t16, t18]", http.StatusBadRequest)
        return
    }

    movie := models.Movie{
        Title:          input.Title,
        AgeCategory:    cat,
        Duration:       input.Duration,
        Showtime:       showtime,
        TotalSeats:     input.TotalSeats,
        AvailableSeats: input.TotalSeats,
    }

    res, err := db.MovieColl.InsertOne(r.Context(), movie)
    if err != nil {
        http.Error(w, "Lỗi tạo phim", http.StatusInternalServerError)
        return
    }
    movie.ID = res.InsertedID.(primitive.ObjectID)

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    _ = json.NewEncoder(w).Encode(movie)
}

func UpdateMovieHandler(w http.ResponseWriter, r *http.Request) {
    idParam := mux.Vars(r)["id"]
    movieID, err := primitive.ObjectIDFromHex(idParam)
    if err != nil {
        http.Error(w, "ID phim không hợp lệ", http.StatusBadRequest)
        return
    }

    var input struct {
        Title       *string `json:"title,omitempty"`
        AgeCategory *string `json:"age,omitempty"`
        Duration    *int    `json:"duration,omitempty"`
        Showtime    *string `json:"showtime,omitempty"`
        TotalSeats  *int    `json:"total_seats,omitempty"`
    }
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "Yêu cầu không hợp lệ", http.StatusBadRequest)
        return
    }

    update := bson.M{}
    if input.Title != nil {
        update["title"] = *input.Title
    }
    if input.AgeCategory != nil {
        cat := strings.ToLower(*input.AgeCategory)
        if cat != "p" && cat != "k" && cat != "t13" && cat != "t16" && cat != "t18" {
            http.Error(w, "age phải thuộc [p, k, t13, t16, t18]", http.StatusBadRequest)
            return
        }
        update["age_category"] = cat
    }
    if input.Duration != nil {
        update["duration"] = *input.Duration
    }
    if input.Showtime != nil {
        st, err := time.Parse(time.RFC3339, *input.Showtime)
        if err != nil {
            http.Error(w, "showtime phải là định dạng RFC3339", http.StatusBadRequest)
            return
        }
        update["showtime"] = st
    }
    if input.TotalSeats != nil {
        if *input.TotalSeats <= 0 {
            http.Error(w, "total_seats phải > 0", http.StatusBadRequest)
            return
        }
        update["total_seats"] = *input.TotalSeats
        update["available_seats"] = *input.TotalSeats
    }

    if len(update) == 0 {
        http.Error(w, "Không có dữ liệu để cập nhật", http.StatusBadRequest)
        return
    }

    after := options.FindOneAndUpdate().SetReturnDocument(options.After)
    var movie models.Movie
    err = db.MovieColl.FindOneAndUpdate(r.Context(), bson.M{"_id": movieID}, bson.M{"$set": update}, after).Decode(&movie)
    if err != nil {
        if err == mongo.ErrNoDocuments {
            http.Error(w, "Phim không tìm thấy", http.StatusNotFound)
            return
        }
        http.Error(w, "Lỗi cập nhật phim", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(movie)
}

func DeleteMovieHandler(w http.ResponseWriter, r *http.Request) {
    idParam := mux.Vars(r)["id"]
    movieID, err := primitive.ObjectIDFromHex(idParam)
    if err != nil {
        http.Error(w, "ID phim không hợp lệ", http.StatusBadRequest)
        return
    }

    res, err := db.MovieColl.DeleteOne(r.Context(), bson.M{"_id": movieID})
    if err != nil {
        http.Error(w, "Lỗi xóa phim", http.StatusInternalServerError)
        return
    }
    if res.DeletedCount == 0 {
        http.Error(w, "Phim không tìm thấy", http.StatusNotFound)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}
