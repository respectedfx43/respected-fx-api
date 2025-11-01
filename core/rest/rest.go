package rest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"rfx/cache"
	"rfx/database"
	"rfx/database/mediabase"
	"rfx/log"
	"rfx/models"
	"rfx/notification/email"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gorilla/schema"
	"github.com/rpip/paystack-go"
)

var decoder = schema.NewDecoder()

var (
	accessTknExpiration = (24 * time.Hour) * 14
)

// Claims Struct that will be encoded into a JWT
// jwt.StandardClaims was added as an embedded type, to provide fields like expiry time.
type Claims struct {
	Email       string
	Role        string
	Permissions map[string]map[string]bool
	jwt.StandardClaims
}

type Response struct {
	Status     string `json:"status,omitempty"`
	StatusCode int    `json:"status_code,omitempty"`
	Message    string `json:"message,omitempty"`
	Tkn        string `json:"tkn,omitempty"`
	Data       Data   `json:"data"`
}

type Data struct {
	ClientSecret        string               `json:"client_secret,omitempty"`
	Email               string               `json:"email,omitempty"`
	Name                string               `json:"name,omitempty"`
	ProfilePicture      string               `json:"profile_picture"`
	IsOnboarded         bool                 `json:"is_onboarded"`
	Roles               []models.Role        `json:"roles"`
	Transactions        []models.Transaction `json:"transactions"`
	TxCount             int64                `json:"tx_count"`
	Transaction         models.Transaction   `json:"transaction"`
	Admins              []models.Admin       `json:"admins"`
	Admin               models.Admin         `json:"admin"`
	Currencies          []models.Currency    `json:"currencies"`
	Rates               []models.Currency    `json:"rates"`
	Signature           string               `json:"signature"`
	Timestamp           string               `json:"timestamp"`
	CheckoutURL         string               `json:"checkout_url"`
	CustomersCount      int64                `json:"customers_count"`
	Customers           []models.Customer    `json:"customers"`
	Customer            models.Customer      `json:"customer"`
	Referrals           []models.Referral    `json:"referrals"`
	ReferralsCount      int64                `json:"referrals_count"`
	ReferralID          string               `json:"referral_id"`
	TotalTxBonus        float64              `json:"total_tx_bonus"`
	Banks               []paystack.Bank      `json:"banks"`
	AccountName         string               `json:"account_name"`
	ServiceAvailability bool                 `json:"service_availability"`

	BankAccounts models.Banks  `json:"bank_accounts"`
	Blogs        []models.Blog `json:"blogs"`
}

type Rest struct {
	Secret        string
	DB            database.Interface
	Cache         cache.Interface
	Email         email.Interface
	mediabaseIf   mediabase.Interface
	TxCh          chan *models.Transaction
	serviceLogger log.SLoger
}

func InitRest(Secret string, DB database.Interface, Cache cache.Interface, Email email.Interface, mediabaseIf mediabase.Interface, TxCh chan *models.Transaction, serviceLogger log.SLoger) *Rest {
	return &Rest{
		Secret,
		DB,
		Cache,
		Email,
		mediabaseIf,
		TxCh,
		serviceLogger,
	}
}

func (re *Rest) writeJSON(w http.ResponseWriter, v interface{}) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		re.serviceLogger.Log.Errorln(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if _, err := io.Copy(w, &buf); err != nil {
		re.serviceLogger.Log.Errorln(err)
		return
	}
}

// HealthCheck provides a simple health check endpoint for Railway and other monitoring services
func (re *Rest) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	re.writeJSON(w, Response{
		Status:     "200 OK",
		StatusCode: http.StatusOK,
		Message:    "Service is healthy",
	})
}

func (re *Rest) generateAccessTkn(duration time.Duration, email string) (string, error) {
	expirationTime := time.Now().Add(duration)

	claims := &Claims{
		Email: email,
		StandardClaims: jwt.StandardClaims{
			// In JWT, the expiry time is expressed as unix milliseconds
			ExpiresAt: expirationTime.Unix(),
		},
	}

	tkn := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tknString, err := tkn.SignedString([]byte(re.Secret))
	if err != nil {
		return "", err
	}

	return tknString, nil
}

func (re *Rest) Daemon() {
	go func() {
		// Define the interval
		interval := 60 * time.Minute

		// Create a ticker that ticks at the specified interval
		ticker := time.NewTicker(interval)

		// Set the time zone to WAT (West Africa Time)
		// Define the offset for the "Africa/Lagos" time zone (+1 hour)
		const lagosOffsetSeconds = 3600 // 1 hour * 60 minutes * 60 seconds

		// Set the default time zone to "Africa/Lagos"
		var lagosTimeZone = time.FixedZone("Africa/Lagos", lagosOffsetSeconds)

		// Then, in your code, you can use time.Now().In(lagosTimeZone) directly:
		threshold := time.Now().In(lagosTimeZone).Add(-1 * time.Minute)

		fmt.Println(threshold)

		for range ticker.C {
			re.serviceLogger.Log.Infoln("Deleting Expired Tx")
			err := re.DB.DeleteExpiredTx(threshold)
			if err != nil {
				re.serviceLogger.Log.Errorln(err)
				continue
			}
		}
	}()
}
