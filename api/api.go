package api

import (
	"net/http"
	"rfx/api/admin"
	"rfx/api/client"
	"rfx/cache"
	"rfx/core/rest"
	"rfx/core/websocket"
	"rfx/database"
	"rfx/database/mediabase"
	"rfx/log"
	"rfx/notification/email"
	"time"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

func requestLog(serviceLogger log.SLoger) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t := time.Now()
			next.ServeHTTP(w, r)
			duration := time.Since(t)
			if duration.Milliseconds() > 100 {
				serviceLogger.Log.WithFields(logrus.Fields{
					"Duration":   duration,
					"Method":     r.Method,
					"URL":        r.URL,
					"User Agent": r.UserAgent(),
					"Raddr":      r.RemoteAddr,
					"Host":       r.Host,
					// "Status":     w.StatusCode,
				}).Warningf("Request Log")
				return
			}
			serviceLogger.Log.Infof("Duration: %v\n", duration)
		})
	}
}

func Cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "*")
		w.Header().Set("Access-Control-Allow-Headers", "*")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ServeAPI is responsible for activating the Restful API logic
func Start(secret string, endpoint string, databaseIf database.Interface, cacheIf cache.Interface, emailIf email.Interface, mediabaseIf mediabase.Interface, serviceLogger log.SLoger) error {
	logrus.Infoln("Service Listening On " + endpoint)

	websocket := websocket.InitWebsocket(databaseIf, emailIf, serviceLogger)
	websocket.Daemon()

	rest := rest.InitRest(secret, databaseIf, cacheIf, emailIf, mediabaseIf, websocket.TxCh, serviceLogger)
	rest.Daemon()

	r := mux.NewRouter()

	// Middleware to handle CORS headers
	r.Use(Cors)
	r.Use(requestLog(serviceLogger))

	// Health check endpoint for Railway and monitoring services
	r.Methods("GET").Path("/health").HandlerFunc(rest.HealthCheck)

	// Client route
	cr := r.PathPrefix("/clr").Subrouter()
	client.Route(cr, rest, secret, mediabaseIf, serviceLogger)

	// Admin route
	ar := r.PathPrefix("/ar").Subrouter()
	admin.Route(ar, rest, websocket, secret, mediabaseIf, serviceLogger)

	return http.ListenAndServe(":"+endpoint, r)
}
