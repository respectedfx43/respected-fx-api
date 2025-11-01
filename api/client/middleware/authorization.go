package middleware

import (
	"net/http"
	"rfx/database"
	"rfx/log"

	"github.com/dgrijalva/jwt-go"
	"github.com/gorilla/mux"
)

// Struct that will be encoded into a JWT
// jwt.StandardClaims was added as an embedded type, to provide fields like expiry time.
type Claims struct {
	Email string
	jwt.StandardClaims
}

func Authorization(secret string, database database.Interface, serviceLogger log.SLoger) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var tk string

			// Retrieve the Authorization header from the request
			if tk = r.Header.Get("Authorization"); tk == "" {
				http.Error(w, "access_token is not found in Authorization header.", http.StatusUnauthorized)
				return
			}

			claim := &Claims{}
			tkn, err := jwt.ParseWithClaims(tk, claim, func(token *jwt.Token) (interface{}, error) {
				return []byte(secret), nil
			})

			if err == nil && tkn.Valid {
				serviceLogger.Log.Info("access_tkn valid, continue.")
				next.ServeHTTP(w, r)
			} else {
				// Its expired or tampered with, relogin.
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

		})
	}
}
