package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"cinema-service/models"

	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(secret string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            auth := r.Header.Get("Authorization")
            if auth == "" {
                http.Error(w, "Yêu cầu token", http.StatusUnauthorized)
                return
            }

            parts := strings.SplitN(auth, " ", 2)
            if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
                http.Error(w, "Authorization header phải là Bearer token", http.StatusUnauthorized)
                return
            }

            tokenString := parts[1]
            token, err := jwt.ParseWithClaims(tokenString, &models.Claims{}, func(token *jwt.Token) (interface{}, error) {
                if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                    return nil, fmt.Errorf("invalid signing method")
                }
                return []byte(secret), nil
            })
            if err != nil || !token.Valid {
                http.Error(w, "Token không hợp lệ", http.StatusUnauthorized)
                return
            }

            claims, ok := token.Claims.(*models.Claims)
            if !ok {
                http.Error(w, "Token không hợp lệ", http.StatusUnauthorized)
                return
            }

            ctx := context.WithValue(r.Context(), "user", claims)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

func RoleMiddleware(role string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims, ok := r.Context().Value("user").(*models.Claims)
            if !ok {
                http.Error(w, "Không tìm thấy thông tin user", http.StatusUnauthorized)
                return
            }

            if role == "customer" && claims.Role != "customer" && claims.Role != "admin" {
                http.Error(w, "Chỉ customer hoặc admin mới được dùng", http.StatusForbidden)
                return
            }
            if role == "admin" && claims.Role != "admin" {
                http.Error(w, "Chỉ admin mới được dùng", http.StatusForbidden)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}
