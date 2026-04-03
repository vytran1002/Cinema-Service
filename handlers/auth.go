package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"cinema-service/db"
	"cinema-service/models"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

func RegisterHandler(adminCode, jwtSecret string) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        type req struct {
            Email       string `json:"email"`
            Password    string `json:"password"`
            DateOfBirth string `json:"date_of_birth"`
            Role        string `json:"role,omitempty"`
            AdminCode   string `json:"admin_code,omitempty"`
        }

        var data req
        if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
            http.Error(w, "Yêu cầu không hợp lệ", http.StatusBadRequest)
            return
        }

        data.Email = strings.TrimSpace(data.Email)
        data.Password = strings.TrimSpace(data.Password)
        data.DateOfBirth = strings.TrimSpace(data.DateOfBirth)

        if data.Email == "" || data.Password == "" || data.DateOfBirth == "" {
            http.Error(w, "Vui lòng cung cấp email, password, date_of_birth", http.StatusBadRequest)
            return
        }

        count, _ := db.UserColl.CountDocuments(r.Context(), bson.M{"email": data.Email})
        if count > 0 {
            http.Error(w, "Email đã được đăng ký", http.StatusBadRequest)
            return
        }

        hash, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
        if err != nil {
            http.Error(w, "Lỗi mật khẩu", http.StatusInternalServerError)
            return
        }

        dob, err := time.Parse("2006-01-02", data.DateOfBirth)
        if err != nil {
            http.Error(w, "date_of_birth cần định dạng YYYY-MM-DD", http.StatusBadRequest)
            return
        }

        role := "customer"
        if strings.ToLower(data.Role) == "admin" {
            if data.AdminCode != adminCode {
                http.Error(w, "Mã admin không hợp lệ", http.StatusForbidden)
                return
            }
            role = "admin"
        }

        newUser := models.User{
            Email:       data.Email,
            Password:    string(hash),
            Role:        role,
            DateOfBirth: dob,
        }

        res, err := db.UserColl.InsertOne(r.Context(), newUser)
        if err != nil {
            http.Error(w, "Lỗi khi tạo người dùng", http.StatusInternalServerError)
            return
        }

        newUser.ID = res.InsertedID.(primitive.ObjectID)
        newUser.Password = ""

        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated)
        _ = json.NewEncoder(w).Encode(newUser)
    }
}

func LoginHandler(jwtSecret string) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        type req struct {
            Email    string `json:"email"`
            Password string `json:"password"`
        }

        var data req
        if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
            http.Error(w, "Yêu cầu không hợp lệ", http.StatusBadRequest)
            return
        }

        var user models.User
        err := db.UserColl.FindOne(r.Context(), bson.M{"email": data.Email}).Decode(&user)
        if err != nil {
            http.Error(w, "Email hoặc mật khẩu không đúng", http.StatusUnauthorized)
            return
        }

        if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(data.Password)); err != nil {
            http.Error(w, "Email hoặc mật khẩu không đúng", http.StatusUnauthorized)
            return
        }

        exp := time.Now().Add(72 * time.Hour)
        claims := models.Claims{
            UserID: user.ID.Hex(),
            Email:  user.Email,
            Role:   user.Role,
            RegisteredClaims: jwt.RegisteredClaims{
                ExpiresAt: jwt.NewNumericDate(exp),
                IssuedAt:  jwt.NewNumericDate(time.Now()),
            },
        }

        token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
        signed, err := token.SignedString([]byte(jwtSecret))
        if err != nil {
            http.Error(w, "Lỗi tạo token", http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(map[string]string{"token": signed})
    }
}
