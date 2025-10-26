package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func forbiddenResponse(echo echo.Context) error {
	return echo.JSON(http.StatusForbidden, map[string]any{"message": "Access forbidden"})
}

func JWTMiddleware(jwtSign string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(echo echo.Context) error {
			path := echo.Request().URL.Path
			if strings.Contains(path, "/login") || strings.Contains(path, "/register") {
				return next(echo)
			}

			authHeader := echo.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.JSON(http.StatusUnauthorized, map[string]any{
					"message": "Authorization header required",
				})
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 {
				return echo.JSON(http.StatusUnauthorized, map[string]any{
					"message": "Invalid authorization format. Use: Bearer <token>",
				})
			}

			if parts[0] != "Bearer" {
				return echo.JSON(http.StatusUnauthorized, map[string]any{
					"message": "Authorization must use Bearer scheme",
				})
			}

			tokenString := parts[1]

			claims := jwt.MapClaims{}
			token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(jwtSign), nil
			})

			if err != nil {
				return echo.JSON(http.StatusUnauthorized, map[string]any{
					"message": "Invalid or expired token",
				})
			}

			if !token.Valid {
				return echo.JSON(http.StatusUnauthorized, map[string]any{
					"message": "Invalid token",
				})
			}

			if token.Method != jwt.SigningMethodHS256 {
				return echo.JSON(http.StatusUnauthorized, map[string]any{
					"message": "Invalid token signing method",
				})
			}

			expAt, err := claims.GetExpirationTime()
			if err != nil {
				return forbiddenResponse(echo)
			}

			if time.Now().After(expAt.Time) {
				return forbiddenResponse(echo)
			}

			userID, ok := claims["id"].(string)
			if !ok {
				return forbiddenResponse(echo)
			}

			username, _ := claims["username"].(string)

			echo.Set("id", userID)
			echo.Set("username", username)

			return next(echo)
		}
	}
}
