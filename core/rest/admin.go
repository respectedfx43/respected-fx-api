package rest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rfx/models"
	"strconv"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/google/uuid"
	expo "github.com/oliveroneill/exponent-server-sdk-golang/sdk"
	"github.com/rs/xid"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// Auth
func (re *Rest) generateAdminAccessTkn(duration time.Duration, email string, role models.Role) (string, error) {
	expirationTime := time.Now().Add(duration)

	claims := &Claims{
		Email:       email,
		Role:        role.Name,
		Permissions: role.Permissions,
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

func (re *Rest) AdminLogin(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Error(err)
		return
	}

	creds, err := re.DB.GetAdminCredential(r.PostForm.Get("email"))
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if err = bcrypt.CompareHashAndPassword([]byte(creds.Password), []byte(r.PostForm.Get("password"))); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Generate jwt access token.
	atknString, err := re.generateAdminAccessTkn(accessTknExpiration, r.PostForm.Get("email"), creds.Role)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Set the token and expiration time as a header
	tokenWithExpiration := fmt.Sprintf("%s|%d", atknString, time.Now().Add(accessTknExpiration).Unix())
	// w.Header().Set("Authorization", tokenWithExpiration)

	// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
	re.writeJSON(w, Response{
		Status:     "200 OK",
		StatusCode: 200,
		Message:    "Login Successfull",
		Tkn:        tokenWithExpiration,
		Data: Data{
			Name:           creds.Name,
			ProfilePicture: creds.ProfilePicture,
		},
	})
}

// Currency
func (re *Rest) AddCurrency(w http.ResponseWriter, r *http.Request) {
	fmt.Println("got here addcurrency")

	data := r.FormValue("data")
	var newCurrency models.Currency

	err := json.Unmarshal([]byte(data), &newCurrency)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	newCurrency.Status = "Active"
	newCurrency.LastUpdate = time.Now().Format("2006-01-02 3:4:5 pm")

	fmt.Println(newCurrency)

	// save data to database
	err = re.DB.AddCurrency(&newCurrency)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
	re.writeJSON(w, Response{
		Status:     "201",
		StatusCode: http.StatusCreated,
		Message:    "Role Created Successfull",
	})
}

func (re *Rest) GetCurrencies(w http.ResponseWriter, r *http.Request) {
	// save data to database
	currencies, err := re.DB.GetCurrencies()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Currencies: *currencies,
		},
	})
}

func (re *Rest) EditCurrency(w http.ResponseWriter, r *http.Request) {
	data := r.FormValue("data")
	var updatedCurrency models.Currency

	err := json.Unmarshal([]byte(data), &updatedCurrency)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	updatedCurrency.LastUpdate = time.Now().Format("2006-01-02 3:4:5 pm")

	fmt.Println(updatedCurrency)

	// save data to database
	err = re.DB.UpdateCurrency(&updatedCurrency)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Currency updated successfull",
	})
}

func (re *Rest) GetAdmins(w http.ResponseWriter, r *http.Request) {
	// save data to database
	admins, err := re.DB.GetAdmins()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Admins: *admins,
		},
	})
}

func (re *Rest) UpdateAdmin(w http.ResponseWriter, r *http.Request) {
	data := r.FormValue("data")
	var updatedAdmin models.Admin

	err := json.Unmarshal([]byte(data), &updatedAdmin)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	fmt.Println(updatedAdmin)

	// save data to database
	err = re.DB.UpdateAdmin(&updatedAdmin)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Currency updated successfull",
	})
}

func (re *Rest) AddAdmin(w http.ResponseWriter, r *http.Request) {
	data := r.FormValue("data")
	var a models.Admin

	err := json.Unmarshal([]byte(data), &a)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Check if there is an already existing account with the email.
	if err = re.DB.CheckAdminCredential(a.Email); err != mongo.ErrNoDocuments {
		w.WriteHeader(http.StatusConflict)
		re.writeJSON(w, Response{
			Status:     "409",
			StatusCode: http.StatusConflict,
			Message:    "Account already exist with this email",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Generate hash from raw password string and store.
	if bytes, err := bcrypt.GenerateFromPassword([]byte(a.Password), 5); err == nil {
		a.Password = string(bytes)
	} else {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	a.Status = "Active"
	a.ProfilePicture = ""
	a.Address = ""
	a.Activities = []models.Activity{}
	a.Joined = time.Now().Format("2006-01-02 3:4:5 pm")

	// Store credentials to database.
	err = re.DB.AddAdmin(&a)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "201",
		StatusCode: http.StatusCreated,
		Message:    "Admin Created Successfully",
	})
}

// Roles
func (re *Rest) AddRole(w http.ResponseWriter, r *http.Request) {
	fmt.Println("got here addRole")

	data := r.FormValue("data")
	var newRole models.Role

	err := json.Unmarshal([]byte(data), &newRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// save data to database
	err = re.DB.AddRole(&newRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
	re.writeJSON(w, Response{
		Status:     "201",
		StatusCode: http.StatusCreated,
		Message:    "Role Created Successfull",
	})
}

func (re *Rest) GetRoles(w http.ResponseWriter, r *http.Request) {
	// save data to database
	roles, err := re.DB.GetRoles()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Roles: *roles,
		},
	})
}

func (re *Rest) DeleteRole(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Error(err)
		return
	}

	// Delete Role
	err = re.DB.DeleteRole(r.PostForm.Get("name"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Role Deleted Successfully",
	})
}

func (re *Rest) GetAdminTransactions(w http.ResponseWriter, r *http.Request) {
	count, err := strconv.ParseInt(r.URL.Query().Get("count"), 10, 64)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	offset, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// save data to database
	txs, txCount, err := re.DB.GetAdminTransactions(count, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.serviceLogger.Log.Error(txCount)

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Transactions: *txs,
			TxCount:      txCount,
		},
	})
}

func (re *Rest) GetUserTransactions(w http.ResponseWriter, r *http.Request) {
	email := getEmailQueryParam(r, "email")

	// save data to database
	txs, err := re.DB.GetUserTransactions(email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Transactions: *txs,
		},
	})
}

func (re *Rest) GetFilteredTransactions(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("filter")
	period := r.URL.Query().Get("period")

	// save data to database
	txs, err := re.DB.GetFilteredTransactions(filter, period)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Transactions: *txs,
		},
	})
}

// Customers
func (re *Rest) GetCustomers(w http.ResponseWriter, r *http.Request) {
	count, err := strconv.ParseInt(r.URL.Query().Get("count"), 10, 64)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	offset, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// save data to database
	customers, customersCount, err := re.DB.GetCustomersAdmin(count, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Customers:      *customers,
			CustomersCount: customersCount,
		},
	})
}

// Referrals
func (re *Rest) GetReferralsAdmin(w http.ResponseWriter, r *http.Request) {
	count, err := strconv.ParseInt(r.URL.Query().Get("count"), 10, 64)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	offset, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// save data to database
	referrals, referralsCount, err := re.DB.GetReferralsAdmin(count, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Referrals:      *referrals,
			ReferralsCount: referralsCount,
		},
	})
}

func (re *Rest) ApproveTransaction(w http.ResponseWriter, r *http.Request) {
	TxID := r.FormValue("TxID")
	adminEmail := r.FormValue("email")
	amount := r.FormValue("amount")
	sell := r.FormValue("sell")
	total := r.FormValue("total")

	if err := re.DB.ApproveTransaction(TxID, adminEmail); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error approving transaction",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Handle Push
	//Retieve the push token from database
	fmt.Println("intiator email:", r.FormValue("txInitiatorEmail"))
	creds, err := re.DB.GetCredential(r.FormValue("txInitiatorEmail"))
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Create a new Expo SDK client
	client := expo.NewPushClient(nil)

	// Publish message
	response, err := client.Publish(
		&expo.PushMessage{
			To:       []expo.ExponentPushToken{expo.ExponentPushToken(creds.PushTkn)},
			Data:     map[string]string{"TxID": TxID},
			Sound:    "default",
			Title:    "RespectedFX BDC",
			Body:     "Transaction completed successfully",
			Priority: expo.DefaultPriority,
		},
	)

	// Check errors
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
	}

	// Validate responses
	if response.ValidateResponse() != nil {
		fmt.Println(response.PushMessage.To, "failed")
	}

	//Handle referer
	// Check if the tx initiator has a referer
	pf, err := re.DB.GetProfile(r.FormValue("txInitiatorEmail"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.serviceLogger.Log.Infoln("referer bonus alocated to: ", pf.RefererID)
	fmt.Println("Amount", total)
	if pf.RefererID != "" {
		var convertedAmount float64
		if sell != "NGN" {
			convertedAmount, err = strconv.ParseFloat(amount, 64)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
		} else {
			convertedAmount, err = strconv.ParseFloat(total, 64)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
		}

		// Create a new account.
		ref := new(models.Referral)

		// Define the offset for the "Africa/Lagos" time zone (+1 hour)
		const lagosOffsetSeconds = 3600 // 1 hour * 60 minutes * 60 seconds

		// Set the default time zone to "Africa/Lagos"
		var lagosTimeZone = time.FixedZone("Africa/Lagos", lagosOffsetSeconds)

		// Then, in your code, you can use time.Now().In(lagosTimeZone) directly:
		ref.Date = time.Now().In(lagosTimeZone)
		ref.TxAmount = convertedAmount
		ref.TxID = TxID
		ref.ReferralID = pf.RefererID
		ref.Type = "payin"
		ref.Status = "Successful"

		//Generate referral Tx id
		ref.ID = xid.New().String()

		//Retrieve the profile by ref id
		pf, err := re.DB.GetProfileByRefID(pf.RefererID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			re.serviceLogger.Log.Errorln(err)
			return
		}

		ref.Email = pf.Email

		if err := re.DB.AddReferral(*ref); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			re.serviceLogger.Log.Errorln(err)
			return
		}

		if err := re.DB.AddReferralBonus(pf.Email, convertedAmount); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			re.serviceLogger.Log.Errorln(err)
			return
		}
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Transaction approved successfully",
	})
}

func (re *Rest) PaymentConfirmed(w http.ResponseWriter, r *http.Request) {
	TxID := r.FormValue("TxID")
	adminEmail := r.FormValue("email")

	if err := re.DB.TxPaymentConfirmed(TxID, adminEmail); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error approving transaction",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Handle Push
	//Retieve the push token from database
	fmt.Println("intiator email:", r.FormValue("txInitiatorEmail"))
	creds, err := re.DB.GetCredential(r.FormValue("txInitiatorEmail"))
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Create a new Expo SDK client
	client := expo.NewPushClient(nil)

	// Publish message
	response, err := client.Publish(
		&expo.PushMessage{
			To:       []expo.ExponentPushToken{expo.ExponentPushToken(creds.PushTkn)},
			Data:     map[string]string{"TxID": TxID},
			Sound:    "default",
			Title:    "RespectedFX BDC",
			Body:     "Payment confirmed",
			Priority: expo.DefaultPriority,
		},
	)

	// Check errors
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
	}

	// Validate responses
	if response.ValidateResponse() != nil {
		fmt.Println(response.PushMessage.To, "failed")
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Transaction approved successfully",
	})
}

func (re *Rest) DeclineTransaction(w http.ResponseWriter, r *http.Request) {
	TxID := r.FormValue("TxID")
	message := r.FormValue("message")
	adminEmail := r.FormValue("email")

	// Check if there is an already existing account with the email.
	if err := re.DB.DeclineTransaction(TxID, message, adminEmail); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error approving transaction",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// ! send push and email to client.
	// Handle Push
	//Retieve the push token from database
	fmt.Println("intiator email:", r.FormValue("txInitiatorEmail"))
	creds, err := re.DB.GetCredential(r.FormValue("txInitiatorEmail"))
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Create a new Expo SDK client
	client := expo.NewPushClient(nil)

	// Publish message
	response, err := client.Publish(
		&expo.PushMessage{
			To:       []expo.ExponentPushToken{expo.ExponentPushToken(creds.PushTkn)},
			Data:     map[string]string{"TxID": TxID},
			Sound:    "default",
			Title:    "RespectedFX BDC",
			Body:     "Transaction declined",
			Priority: expo.DefaultPriority,
		},
	)

	// Check errors
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
	}

	// Validate responses
	if response.ValidateResponse() != nil {
		fmt.Println(response.PushMessage.To, "failed")
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Transaction declined successfully",
	})
}

func (re *Rest) ReopenTransaction(w http.ResponseWriter, r *http.Request) {
	TxID := r.FormValue("TxID")

	// ! consider and process referer bonus. for the transaction - do this in transaction approval

	// Check if there is an already existing account with the email.
	if err := re.DB.ReopenTransaction(TxID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error approving transaction",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Handle Push
	//Retieve the push token from database
	fmt.Println("intiator email:", r.FormValue("txInitiatorEmail"))
	creds, err := re.DB.GetCredential(r.FormValue("txInitiatorEmail"))
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Create a new Expo SDK client
	client := expo.NewPushClient(nil)

	// Publish message
	response, err := client.Publish(
		&expo.PushMessage{
			To:       []expo.ExponentPushToken{expo.ExponentPushToken(creds.PushTkn)},
			Data:     map[string]string{"TxID": TxID},
			Sound:    "default",
			Title:    "RespectedFX BDC",
			Body:     "Transaction reopened",
			Priority: expo.DefaultPriority,
		},
	)

	// Check errors
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
	}

	// Validate responses
	if response.ValidateResponse() != nil {
		fmt.Println(response.PushMessage.To, "failed")
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Transaction reopened",
	})
}

func (re *Rest) GetAdminProfile(w http.ResponseWriter, r *http.Request) {
	email := getEmailQueryParam(r, "email")

	fmt.Println(email)

	adm, err := re.DB.GetAdminProfile(email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200 OK",
		StatusCode: 200,
		Message:    "",
		Data: Data{
			Admin: *adm,
		},
	})
}

func (re *Rest) UpdateAdminProfile(w http.ResponseWriter, r *http.Request) {
	data := r.FormValue("data")
	var updatedProfile models.Admin

	err := json.Unmarshal([]byte(data), &updatedProfile)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error updating profile",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	fmt.Println(updatedProfile)
	if r.PostFormValue("profile-url") != "" {
		updatedProfile.ProfilePicture = r.PostFormValue("profile-url")
	}

	// save data to database
	err = re.DB.UpdateAdminProfile(&updatedProfile)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error updating profile",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Currency updated successfull",
		Data: Data{
			ProfilePicture: updatedProfile.ProfilePicture,
			Name:           updatedProfile.Name,
			Email:          updatedProfile.Email,
		},
	})
}

func (re *Rest) GetFilteredReferrals(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("filter")
	period := r.URL.Query().Get("period")

	// save data to database
	refs, err := re.DB.GetFilteredReferrals(filter, period)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Referrals: *refs,
		},
	})
}

func (re *Rest) ApproveReferral(w http.ResponseWriter, r *http.Request) {
	refID := r.FormValue("refID")
	adminEmail := r.FormValue("email")
	amount := r.FormValue("amount")

	if err := re.DB.ApproveReferral(refID, adminEmail); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error approving transaction",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Handle Push
	//Retieve the push token from database
	creds, err := re.DB.GetCredential(r.FormValue("refererEmail"))
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Create a new Expo SDK client
	client := expo.NewPushClient(nil)

	// Publish message
	response, err := client.Publish(
		&expo.PushMessage{
			To:       []expo.ExponentPushToken{expo.ExponentPushToken(creds.PushTkn)},
			Data:     map[string]string{"refID": refID},
			Sound:    "default",
			Title:    "RespectedFX BDC",
			Body:     fmt.Sprintf("Referral bonus withdrawal-request successful. You have been credited with: ₦%s.", amount),
			Priority: expo.DefaultPriority,
		},
	)

	// Check errors
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
	}

	// Validate responses
	if response.ValidateResponse() != nil {
		fmt.Println(response.PushMessage.To, "failed")
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Referral bonus withdrawal approved successfully",
	})
}

func (re *Rest) DeclineReferral(w http.ResponseWriter, r *http.Request) {
	refID := r.FormValue("refID")
	message := r.FormValue("message")
	adminEmail := r.FormValue("email")

	// Check if there is an already existing account with the email.
	if err := re.DB.DeclineReferralBonus(refID, message, adminEmail); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error approving transaction",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// ! send push and email to client.
	// Handle Push
	//Retieve the push token from database
	creds, err := re.DB.GetCredential(r.FormValue("refererEmail"))
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Create a new Expo SDK client
	client := expo.NewPushClient(nil)

	// Publish message
	response, err := client.Publish(
		&expo.PushMessage{
			To:       []expo.ExponentPushToken{expo.ExponentPushToken(creds.PushTkn)},
			Data:     map[string]string{"refID": refID},
			Sound:    "default",
			Title:    "RespectedFX BDC",
			Body:     "Referral bonus withdrawal-request declined.",
			Priority: expo.DefaultPriority,
		},
	)

	// Check errors
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
	}

	// Validate responses
	if response.ValidateResponse() != nil {
		fmt.Println(response.PushMessage.To, "failed")
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Referral withdrawal declined successfully",
	})
}

func (re *Rest) ReopenReferral(w http.ResponseWriter, r *http.Request) {
	refID := r.FormValue("refID")

	// ! consider and process referer bonus. for the transaction - do this in transaction approval

	// Check if there is an already existing account with the email.
	if err := re.DB.ReopenReferral(refID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error approving transaction",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Handle Push
	//Retieve the push token from database
	creds, err := re.DB.GetCredential(r.FormValue("refererEmail"))
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Create a new Expo SDK client
	client := expo.NewPushClient(nil)

	// Publish message
	response, err := client.Publish(
		&expo.PushMessage{
			To:       []expo.ExponentPushToken{expo.ExponentPushToken(creds.PushTkn)},
			Data:     map[string]string{"refID": refID},
			Sound:    "default",
			Title:    "RespectedFX BDC",
			Body:     "Referral bonus withdrawal request reopened",
			Priority: expo.DefaultPriority,
		},
	)

	// Check errors
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
	}

	// Validate responses
	if response.ValidateResponse() != nil {
		fmt.Println(response.PushMessage.To, "failed")
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Rederral bonus withdrawal-reequest reopened",
	})
}

// Blog
func (re *Rest) AddBlog(w http.ResponseWriter, r *http.Request) {
	data := r.FormValue("data")
	var newBlog models.Blog

	err := json.Unmarshal([]byte(data), &newBlog)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	newBlog.ID = uuid.New().String()
	newBlog.TimeStamp = time.Now().UTC()

	fmt.Println(newBlog)

	// save data to database
	err = re.DB.AddBlog(&newBlog)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
	re.writeJSON(w, Response{
		Status:     "201",
		StatusCode: http.StatusCreated,
		Message:    "Blog Created Successfull",
	})
}

func (re *Rest) GetBlogs(w http.ResponseWriter, r *http.Request) {
	// save data to database
	blogs, err := re.DB.GetBlogs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Blogs: *blogs,
		},
	})
}

func (re *Rest) GetBankAccounts(w http.ResponseWriter, r *http.Request) {
	val, err := re.DB.GetBanks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	fmt.Println(val.Value)

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			BankAccounts: val,
		},
	})
}

func (re *Rest) AddBankAccount(w http.ResponseWriter, r *http.Request) {
	data := r.FormValue("data")
	var newBankAccount models.Value

	err := json.Unmarshal([]byte(data), &newBankAccount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// save data to database
	err = re.DB.AddBankAccount(newBankAccount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
	re.writeJSON(w, Response{
		Status:     "201",
		StatusCode: http.StatusCreated,
		Message:    "Bank Account Added Successfull",
	})
}

func (re *Rest) EditBankAccount(w http.ResponseWriter, r *http.Request) {
	data := r.FormValue("data")
	var newBankAccount models.Banks

	err := json.Unmarshal([]byte(data), &newBankAccount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	fmt.Println(newBankAccount)
	// save data to database
	err = re.DB.EditBankAccount(newBankAccount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
	re.writeJSON(w, Response{
		Status:     "201",
		StatusCode: http.StatusCreated,
		Message:    "Bank Account Updated Successfull",
	})
}

func (re *Rest) UpdateAdminPassword(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Error(err)
		return
	}

	cp := r.FormValue("currect-password")
	np := r.FormValue("new-password")

	fmt.Println("---------", cp, np)

	email := getEmailQueryParam(r, "email")

	creds, err := re.DB.GetAdminCredential(email)
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if err = bcrypt.CompareHashAndPassword([]byte(creds.Password), []byte(cp)); err != nil {
		// w.WriteHeader(http.StatusUnauthorized)
		re.writeJSON(w, Response{
			Status:     "406",
			StatusCode: http.StatusNotAcceptable,
			Message:    "Current password does not match your current password",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Generate hash from raw password string and store.
	if bytes, err := bcrypt.GenerateFromPassword([]byte(np), 5); err == nil {
		np = string(bytes)
	} else {
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error updating password",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// save data to database
	err = re.DB.UpdateAdminPassword(np, email)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error updating password",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Password updated successfull",
	})
}
