package rest

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"rfx/models"
	"strconv"
	"strings"
	"time"

	"github.com/cloudinary/cloudinary-go/api"
	expo "github.com/oliveroneill/exponent-server-sdk-golang/sdk"
	"github.com/rpip/paystack-go"
	"github.com/rs/xid"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func getEmailQueryParam(r *http.Request, key string) string {
	if r == nil || r.URL == nil {
		return ""
	}

	rawValue := ""
	for _, pair := range strings.Split(r.URL.RawQuery, "&") {
		if pair == "" {
			continue
		}

		parts := strings.SplitN(pair, "=", 2)
		paramKey, err := url.QueryUnescape(parts[0])
		if err != nil || paramKey != key {
			continue
		}

		if len(parts) == 1 {
			return ""
		}

		rawValue = parts[1]
		break
	}

	if rawValue == "" {
		return strings.TrimSpace(r.URL.Query().Get(key))
	}

	decodedValue, err := url.PathUnescape(rawValue)
	if err != nil {
		return strings.TrimSpace(r.URL.Query().Get(key))
	}

	return strings.TrimSpace(decodedValue)
}

// WebhookPayload represents the structure of the FinCra webhook payload -----------------------------
type WebhookPayload struct {
	Event string `json:"event"`
	Data  struct {
		ID                    int            `json:"id"`
		Authorization         Auth           `json:"authorization"`
		AuthModel             string         `json:"auth_model"`
		Amount                float64        `json:"amount"`
		AmountReceived        float64        `json:"amountReceived"`
		Currency              string         `json:"currency"`
		Fee                   float64        `json:"fee"`
		VAT                   float64        `json:"vat"`
		Message               string         `json:"message"`
		Status                string         `json:"status"`
		Reference             string         `json:"reference"`
		Description           string         `json:"description"`
		Type                  string         `json:"type"`
		Customer              Customer       `json:"customer"`
		Metadata              Metadata       `json:"metadata"`
		SettlementDestination string         `json:"settlementDestination"`
		VirtualAccount        VirtualAccount `json:"virtualAccount"`
		AmountToSettle        float64        `json:"amountToSettle"`
		ChargeReference       string         `json:"chargeReference"`
	} `json:"data"`
}

// Auth represents the authorization details
type Auth struct {
	Mode     interface{} `json:"mode"`
	Redirect interface{} `json:"redirect"`
	Metadata interface{} `json:"metadata"`
}

// Customer represents the customer details
type Customer struct {
	Name        string      `json:"name"`
	Email       string      `json:"email"`
	PhoneNumber interface{} `json:"phoneNumber"`
}

// Metadata represents the metadata details
type Metadata struct{}

// VirtualAccount represents the virtual account details
type VirtualAccount struct {
	BankName           string      `json:"bankName"`
	ID                 string      `json:"id"`
	BankCode           string      `json:"bankCode"`
	AccountName        string      `json:"accountName"`
	AccountNumber      string      `json:"accountNumber"`
	SessionID          string      `json:"sessionId"`
	ChannelName        string      `json:"channelName"`
	PayerAccountNumber string      `json:"payerAccountNumber"`
	PayerAccountName   string      `json:"payerAccountName"`
	PayerBankName      string      `json:"payerBankName"`
	PayerBankCode      interface{} `json:"payerBankCode"`
	ExpiresAt          string      `json:"expiresAt"`
	Business           string      `json:"business"`
}

// ------------------------------------------------------------------------------------

type BVNResolutionResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		VerificationStatus string `json:"verificationStatus"`
		Response           struct {
			FirstName   string `json:"firstName"`
			MiddleName  string `json:"middleName"`
			LastName    string `json:"lastName"`
			Gender      string `json:"gender"`
			DateOfBirth string `json:"dateOfBirth"`
			PhoneNo     string `json:"phoneNo"`
			PixBase64   string `json:"pixBase64"`
		} `json:"response"`
	} `json:"data"`
}

// Define the expected structure of the webhook payload
type FlutterwaveWebhookPayload struct {
	Event string `json:"event"`
	Data  struct {
		ID                int    `json:"id"`
		TxRef             string `json:"tx_ref"`
		FlwRef            string `json:"flw_ref"`
		Amount            int    `json:"amount"`
		Currency          string `json:"currency"`
		Status            string `json:"status"`
		PaymentType       string `json:"payment_type"`
		ProcessorResponse string `json:"processor_response"`
		Customer          struct {
			ID    int    `json:"id"`
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"customer"`
	} `json:"data"`
}

// --------------------------------------------------------------------------------

func (re *Rest) ClientSignup(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Error(err)
		return
	}

	// retrieve from cache
	if r.PostForm.Get("email") == "" {
		re.writeJSON(w, Response{
			Status:     "417 Status Expectation Failed",
			StatusCode: http.StatusExpectationFailed,
			Message:    "Incorrect email verification pin",
		})
		return
	}

	if data, ok := re.Cache.GetPasswordResetPin(r.PostForm.Get("email")); ok {
		rPin := data.(string)

		// Validate pin
		if r.PostForm.Get("pin") != rPin {
			re.writeJSON(w, Response{
				Status:     "417 Status Expectation Failed",
				StatusCode: http.StatusExpectationFailed,
				Message:    "Incorrect email verification pin",
			})
			return
		} else {
			re.Cache.DeletePasswordResetPin(r.PostForm.Get("email"))
		}
	} else {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Create a new account.
	c := new(models.Customer)

	decoder.IgnoreUnknownKeys(true)

	err = decoder.Decode(c, r.PostForm)
	if err != nil {
		w.WriteHeader(500)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	//! during signup alsways upload placeholder profile picture.
	c.ProfilePicture = ""

	c.PushTkn = r.FormValue("push_tkn")
	c.RefererID = r.FormValue("referer_id")
	c.IsOnboarded = false
	c.BankAccounts = []models.BankAccount{}
	c.Activities = []models.Activity{}
	c.Status = "Active"
	c.ReferralBonusAmount = 0

	// Set the time zone to WAT (West Africa Time)
	// Define the offset for the "Africa/Lagos" time zone (+1 hour)
	const lagosOffsetSeconds = 3600 // 1 hour * 60 minutes * 60 seconds

	// Set the default time zone to "Africa/Lagos"
	var lagosTimeZone = time.FixedZone("Africa/Lagos", lagosOffsetSeconds)

	// Then, in your code, you can use time.Now().In(lagosTimeZone) directly:
	c.Joined = time.Now().In(lagosTimeZone)
	// c.Joined = now.Format("2006-01-02 3:04:05 PM")

	//Generate referal id
	c.ReferalID = xid.New().String()

	// Generate hash from raw password string and store.
	if bytes, err := bcrypt.GenerateFromPassword([]byte(c.Password), 5); err == nil {
		c.Password = string(bytes)
	} else {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Store credentials to database.
	err = re.DB.AddCustomer(c)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Generate jwt access token.
	atknString, err := re.generateAccessTkn(accessTknExpiration, r.PostForm.Get("email"))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Set the token and expiration time as a header
	tokenWithExpiration := fmt.Sprintf("%s|%d", atknString, time.Now().Add(accessTknExpiration).Unix())
	// w.Header().Set("Authorization", tokenWithExpiration)

	// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
	w.WriteHeader(http.StatusOK)
	re.writeJSON(w, Response{
		Status:     "200 OK",
		StatusCode: 200,
		Message:    "Account Created",
		Tkn:        tokenWithExpiration,
		Data: Data{
			IsOnboarded:    c.IsOnboarded,
			Email:          c.Email,
			Name:           c.FullName,
			ProfilePicture: c.ProfilePicture,
		},
	})

	resStatus, err := re.Email.SendWelcomeEmail(c.FullName, c.Email)
	if err != nil || resStatus != 202 {
		re.serviceLogger.Log.Errorln(err)
	}
}

func (re *Rest) ClientLogin(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Error(err)
		return
	}

	creds, err := re.DB.GetCredential(r.PostForm.Get("email"))
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if creds.Status == "Inactive" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if err = bcrypt.CompareHashAndPassword([]byte(creds.Password), []byte(r.PostForm.Get("password"))); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	//Update account push tkn
	if r.PostForm.Get("push_tkn") != "" {
		err = re.DB.UpdatePushTkn(r.PostForm.Get("email"), r.PostForm.Get("push_tkn"))
		if err != nil {
			re.serviceLogger.Log.Errorln(err)
			w.WriteHeader(http.StatusNotFound)
			return
		}
	}

	// Generate jwt access token.
	atknString, err := re.generateAccessTkn(accessTknExpiration, r.PostForm.Get("email"))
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
		Message:    "Login Successful",
		Tkn:        tokenWithExpiration,
		Data: Data{
			IsOnboarded:    creds.IsOnboarded,
			Email:          creds.Email,
			Name:           creds.FullName,
			ProfilePicture: creds.ProfilePicture,
		},
	})
}

func (re *Rest) ClientLogout(w http.ResponseWriter, r *http.Request) {
	email := getEmailQueryParam(r, "email")
	re.serviceLogger.Log.Infoln("Deleting PushTkn....")

	err := re.DB.DeletePushTkn(email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
	re.writeJSON(w, Response{
		Status:     "200 OK",
		StatusCode: 200,
		Message:    "Logout Successful",
	})
}

func (re *Rest) ClientOnboarded(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Error(err)
		return
	}

	err = re.DB.ClientOnboarded(r.PostForm.Get("email"))
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200 OK",
		StatusCode: 200,
		Message:    "Client Onboarded",
	})
}

func (re *Rest) GetRates(w http.ResponseWriter, r *http.Request) {
	// save data to database
	currencies, err := re.DB.GetRates()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Rates: *currencies,
		},
	})
}

func (re *Rest) GetSignature(w http.ResponseWriter, r *http.Request) {
	pID := r.URL.Query().Get("public_id")
	overwrite := r.URL.Query().Get("overwrite")
	upload_preset := r.URL.Query().Get("upload_preset")
	timestamp := time.Now().Unix()

	fmt.Println(pID, overwrite, upload_preset)

	ParamsToSign := make(url.Values)
	ParamsToSign["overwrite"] = []string{overwrite}
	ParamsToSign["public_id"] = []string{pID}
	ParamsToSign["timestamp"] = []string{fmt.Sprintf("%d", timestamp)}
	ParamsToSign["upload_preset"] = []string{upload_preset}

	signature, err := api.SignParameters(ParamsToSign, "YoVyOQ-uoCP3CVhqB0CoohPIxT0")

	fmt.Println(signature, err)

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Signature: signature,
			Timestamp: fmt.Sprintf("%d", timestamp),
		},
	})
}

func (re *Rest) GetProfile(w http.ResponseWriter, r *http.Request) {
	email := getEmailQueryParam(r, "email")

	usr, err := re.DB.GetProfile(email)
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
			Customer: *usr,
		},
	})
}

func (re *Rest) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	data := r.FormValue("data")
	var updatedProfile models.Customer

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
	if r.PostFormValue("profile_picture_url") != "" {
		updatedProfile.ProfilePicture = r.PostFormValue("profile_picture_url")
	}

	if r.PostFormValue("valid_id_url") != "" {
		updatedProfile.ValidID = r.PostFormValue("valid_id_url")
	}

	if r.PostFormValue("proof_of_address_url") != "" {
		updatedProfile.ProofOfAddress = r.PostFormValue("proof_of_address_url")
	}

	// save data to database
	err = re.DB.UpdateProfile(&updatedProfile)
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
			Name:           updatedProfile.FullName,
			Email:          updatedProfile.Email,
		},
	})
}

func (re *Rest) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	cp := r.FormValue("currect-password")
	np := r.FormValue("new-password")

	fmt.Println(cp, np)

	email := getEmailQueryParam(r, "email")

	creds, err := re.DB.GetCredential(email)
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if err = bcrypt.CompareHashAndPassword([]byte(creds.Password), []byte(cp)); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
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
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500",
			StatusCode: http.StatusInternalServerError,
			Message:    "Error updating password",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// save data to database
	err = re.DB.UpdatePassword(np, email)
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

func (re *Rest) CreateTx(w http.ResponseWriter, r *http.Request) {
	paymentProcessor := r.URL.Query().Get("payment-processor")
	newTx := r.FormValue("tx")
	tx := new(models.Transaction)

	err := json.Unmarshal([]byte(newTx), tx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	if paymentProcessor == "false" {
		tx.ProofOfPayment = r.PostFormValue("url")
	}

	if paymentProcessor == "false" {
		tx.Status = "Confirming Payment"
	} else {
		tx.Status = "Submitted"
	}

	// Set the time zone to WAT (West Africa Time)
	// Define the offset for the "Africa/Lagos" time zone (+1 hour)
	const lagosOffsetSeconds = 3600 // 1 hour * 60 minutes * 60 seconds

	// Set the default time zone to "Africa/Lagos"
	var lagosTimeZone = time.FixedZone("Africa/Lagos", lagosOffsetSeconds)

	// Then, in your code, you can use time.Now().In(lagosTimeZone) directly:
	tx.Date = time.Now().In(lagosTimeZone)

	// save data to database
	err = re.DB.AddTransaction(tx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200 OK",
		StatusCode: 200,
		Message:    "Transaction created successfully.",
	})

	if tx.Status != "Submitted" {
		//! after creating transaction send it via the txchan to be displayed to connected admins.
		re.TxCh <- tx

		//Retieve the push token from database
		creds, err := re.DB.GetCredential(tx.InitiatedBy)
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
				Data:     map[string]string{"TxID": tx.ID},
				Sound:    "default",
				Title:    "RespectedFX BDC",
				Body:     "Transaction Pending",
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
	}
}

func (re *Rest) GetCheckoutURL(w http.ResponseWriter, r *http.Request) {
	email := getEmailQueryParam(r, "email")
	amount := r.URL.Query().Get("amount")
	txID := r.URL.Query().Get("txID")

	fmt.Println(email, amount, txID)

	// Convert the string to a 64-bit integer, then to int32
	amountInt64, err := strconv.ParseInt(amount, 10, 32) // base 10, with 32-bit precision
	if err != nil {
		fmt.Println("Error parsing int:", err)
		return
	}

	// Cast the 64-bit integer to int32
	amountInt32 := int32(amountInt64)

	url := "https://api.flutterwave.com/v3/payments"
	// test_url := "https://sandboxapi.fincra.com/checkout/payments"

	secretKey := "FLWSECK-493bf9d8cff91e9b8b6de435b6d63321-192e403b117vt-X"

	// Payload data
	payload := map[string]interface{}{
		"tx_ref":   txID,
		"amount":   amountInt32,
		"currency": "NGN",
		"customer": map[string]string{
			"email": email,
		},

		"redirect_url": "https://blackscreen.app/",
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		fmt.Println("Error encoding JSON:", err)
		return
	}

	// Create the request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		fmt.Println("Error creating request:", err)
		return
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+secretKey)

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error sending request:", err)
		return
	}
	defer resp.Body.Close()

	var responseData struct {
		Status string `json:"status"`
		Data   struct {
			Link string `json:"link"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&responseData); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200 OK",
		StatusCode: 200,
		Message:    "Checkout_URL Generated",
		Data: Data{
			CheckoutURL: responseData.Data.Link,
		},
	})
}

func (re *Rest) ValidateTxWebhook(w http.ResponseWriter, r *http.Request) {
	re.serviceLogger.Log.Infoln("Validating Tx --------------------------------")

	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		re.serviceLogger.Log.Errorln(err)
		return
	}
	defer r.Body.Close()

	// Parse the webhook payload
	var payload WebhookPayload
	err = json.Unmarshal(body, &payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Process the webhook based on the event type and status
	switch payload.Event {
	case "charge.successful":
		// update transaction status in database to pending
		err = re.DB.UpdateTransaction(payload.Data.Reference, "Pending")
		if err != nil {
			re.serviceLogger.Log.Errorln(err)
			return
		}

		//retrieve tx
		tx, err := re.DB.GetTransaction(payload.Data.Reference)
		if err != nil {
			re.serviceLogger.Log.Errorln(err)
			return
		}

		// send tx to any available admin via websocket
		re.TxCh <- tx

		//Retieve the push token from database
		creds, err := re.DB.GetCredential(tx.InitiatedBy)
		if err != nil {
			re.serviceLogger.Log.Errorln(err)
			return
		}

		// Create a new Expo SDK client
		client := expo.NewPushClient(nil)

		// Publish message
		response, err := client.Publish(
			&expo.PushMessage{
				To:       []expo.ExponentPushToken{expo.ExponentPushToken(creds.PushTkn)},
				Data:     map[string]string{"TxID": payload.Data.Reference},
				Sound:    "default",
				Title:    "RespectedFX BDC",
				Body:     "Transaction Pending",
				Priority: expo.DefaultPriority,
			},
		)

		// Check errors
		if err != nil {
			re.serviceLogger.Log.Errorln(err)
			return
		}

		// Validate responses
		if response.ValidateResponse() != nil {
			fmt.Println(response.PushMessage.To, "failed")
		}

	default:
		fmt.Printf("Unhandled event type: %s\n", payload.Event)
	}

	// Respond with a 200 status code
	w.WriteHeader(http.StatusOK)
}

func (re *Rest) ValidateTxWebhookFW(w http.ResponseWriter, r *http.Request) {
	re.serviceLogger.Log.Infoln("Validating Tx --------------------------------")

	// Set the secret hash to verify the request (store this in your environment)
	secretHash := "7XNUMx45uMhfmND"
	signature := r.Header.Get("verif-hash")

	// Verify the request is from Flutterwave
	if signature != secretHash {
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}

	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusInternalServerError)
		return
	}

	// Parse the webhook payload
	var payload FlutterwaveWebhookPayload
	err = json.Unmarshal(body, &payload)
	if err != nil {
		http.Error(w, "Failed to parse JSON", http.StatusBadRequest)
		return
	}

	// Process the webhook based on the event type and status
	switch strings.ToLower(payload.Data.Status) {
	case "successful":
		// update transaction status in database to pending
		err = re.DB.UpdateTransaction(payload.Data.TxRef, "Pending")
		if err != nil {
			re.serviceLogger.Log.Errorln(err)
			return
		}

		//retrieve tx
		tx, err := re.DB.GetTransaction(payload.Data.TxRef)
		if err != nil {
			re.serviceLogger.Log.Errorln(err)
			return
		}

		// send tx to any available admin via websocket
		re.TxCh <- tx

		//Retieve the push token from database
		creds, err := re.DB.GetCredential(tx.InitiatedBy)
		if err != nil {
			re.serviceLogger.Log.Errorln(err)
			return
		}

		// Create a new Expo SDK client
		client := expo.NewPushClient(nil)

		// Publish message
		response, err := client.Publish(
			&expo.PushMessage{
				To:       []expo.ExponentPushToken{expo.ExponentPushToken(creds.PushTkn)},
				Data:     map[string]string{"TxID": payload.Data.TxRef},
				Sound:    "default",
				Title:    "RespectedFX BDC",
				Body:     "Transaction Pending",
				Priority: expo.DefaultPriority,
			},
		)

		// Check errors
		if err != nil {
			re.serviceLogger.Log.Errorln(err)
			return
		}

		// Validate responses
		if response.ValidateResponse() != nil {
			fmt.Println(response.PushMessage.To, "failed")
		}

	default:
		fmt.Printf("Unhandled event type: %s\n", payload.Event)
	}

	// Respond with a 200 status code
	w.WriteHeader(http.StatusOK)
}

func (re *Rest) GetTxs(w http.ResponseWriter, r *http.Request) {
	email := getEmailQueryParam(r, "email")

	txs, err := re.DB.GetTransactions(email)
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

func (re *Rest) GetTx(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	tx, err := re.DB.GetTransaction(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Transaction: *tx,
		},
	})
}

func (re *Rest) ResolveAccountNumber(w http.ResponseWriter, r *http.Request) {
	accountNumber := r.URL.Query().Get("account_number")
	bankCode := r.URL.Query().Get("bank_code")

	fmt.Println("details: ", accountNumber, bankCode)

	apiKey := "sk_test_914dcaa9d58dc655718904062c8b3038fd10b7ac"
	client := paystack.NewClient(apiKey, nil)

	res, err := client.Bank.ResolveAccountNumber(accountNumber, bankCode)
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(422)
		re.writeJSON(w, Response{
			Status:     "422",
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "Invalid account number",
		})
		return
	}

	// Type assertion to convert to string
	accName, ok := res["account_name"].(string)
	if !ok {
		re.serviceLogger.Log.Errorln("Authorization URL is not a string")
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "",
		Data: Data{
			AccountName: accName,
		},
	})
}

func (re *Rest) ResolveBVN(w http.ResponseWriter, r *http.Request) {
	BVN := r.URL.Query().Get("bvn")

	convBVN, err := strconv.Atoi(BVN)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	apiKey := "sk_test_914dcaa9d58dc655718904062c8b3038fd10b7ac"
	client := paystack.NewClient(apiKey, nil)

	res, err := client.Bank.ResolveBVN(convBVN)
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(422)
		re.writeJSON(w, Response{
			Status:     "422",
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "Invalid account number",
		})
		return
	}

	fmt.Println(res)
	// 	bvn := r.URL.Query().Get("bvn")

	// 	url := "https://api.fincra.com/core/bvn-verification"

	// 	apiSecretKey := "yVwrwV0cvGKCRKm0o1G8jNQkVOqt3QIm"
	// 	apiPublicKey := "pk_NjQ1NGUyZThhYmMwMTkxNjk4ZTJjOWM1OjoxOTg0NjA="

	// 	// payload := strings.NewReader("{\"bvn\":\"22472220986\",\"business\":\"6454e2e8abc0191698e2c9c5\"}")

	// 	// Payload data
	// 	payload := map[string]string{
	// 		"bvn":      bvn,
	// 		"business": "6454e2e8abc0191698e2c9c5",
	// 	}

	// 	jsonPayload, err := json.Marshal(payload)
	// 	if err != nil {
	// 		fmt.Println("Error encoding JSON:", err)
	// 		return
	// 	}

	// 	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))

	// 	req.Header.Set("Content-Type", "application/json")
	// 	req.Header.Set("accept", "application/json")
	// 	req.Header.Set("api-key", apiSecretKey)
	// 	req.Header.Set("x-pub-key", apiPublicKey)

	// 	res, err := http.DefaultClient.Do(req)
	// 	if err != nil {
	// 		re.serviceLogger.Log.Errorln(err)
	// 		return
	// 	}

	// 	defer res.Body.Close()

	// 	body, _ := io.ReadAll(res.Body)

	// 	fmt.Println(string(body))

	// 	var response BVNResolutionResponse
	// 	if err := json.Unmarshal(body, &response); err != nil {
	// 		re.serviceLogger.Log.Errorln(err)
	// 		return
	// 	}

	//	// Concatenate the full name
	//	fullName := fmt.Sprintf("%s %s %s", response.Data.Response.FirstName, response.Data.Response.MiddleName, response.Data.Response.LastName)
	//
	// fmt.Println(string(body))
	//
	//	re.writeJSON(w, Response{
	//		Status:     "200",
	//		StatusCode: http.StatusOK,
	//		Data: Data{
	//			AccountName: fullName,
	//		},
	//	})
}

func (re *Rest) GetBankList(w http.ResponseWriter, r *http.Request) {
	apiKey := "sk_test_914dcaa9d58dc655718904062c8b3038fd10b7ac"
	client := paystack.NewClient(apiKey, nil)

	res, err := client.Bank.List()
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Banks: res.Values,
		},
	})
}

// GenerateRandomPinString generates a random 4-digit PIN in string format
func GenerateRandomPin() (string, error) {
	// The maximum value for a 4-digit PIN is 9999
	max := big.NewInt(10000) // The upper limit is exclusive, so use 10000

	// Generate a random number between 0 and 9999
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}

	// Convert the number to a 4-digit string with leading zeros if necessary
	pin := fmt.Sprintf("%04d", n.Int64())

	return pin, nil
}

func (re *Rest) SendPasswordResetPin(w http.ResponseWriter, r *http.Request) {
	email := getEmailQueryParam(r, "email")

	// Check if there is an already existing account with the email.
	if err := re.DB.CheckCredential(email); err == mongo.ErrNoDocuments {
		// w.WriteHeader(http.StatusConflict)
		re.writeJSON(w, Response{
			Status:     "409",
			StatusCode: http.StatusConflict,
			Message:    "No account exist with this email",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// generate 4 digit pin
	pin, err := GenerateRandomPin()
	if err != nil {
		fmt.Println("Error generating PIN:", err)
		return
	}

	// cache it on server
	ok := re.Cache.SetResetPin(email, pin, time.Minute*10)
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// send pin to client via email
	resStatus, err := re.Email.SendResetPinEmail(email, pin)
	if err != nil || resStatus != 202 {
		re.serviceLogger.Log.Errorln(err)
	}

	// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
	re.writeJSON(w, Response{
		Status:     "200 OK",
		StatusCode: 200,
		Message:    "Password reset pin sent",
	})
}

func (re *Rest) ConfirmPasswordResetPin(w http.ResponseWriter, r *http.Request) {
	email := getEmailQueryParam(r, "email")
	pin := r.URL.Query().Get("pin")

	// retrieve from cache
	if data, ok := re.Cache.GetPasswordResetPin(email); ok {
		rPin := data.(string)

		// Validate pin
		if pin == rPin {
			// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
			re.writeJSON(w, Response{
				Status:     "200 OK",
				StatusCode: 200,
				Message:    "Password reset pin correct",
			})

		} else {
			re.writeJSON(w, Response{
				Status:     "417 Status Expectation Failed",
				StatusCode: http.StatusExpectationFailed,
				Message:    "Incorrect password reset pin ",
			})
		}

	} else {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func (re *Rest) ResetPassword(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	password := r.FormValue("password")

	// Generate hash from raw password string and store.
	if bytes, err := bcrypt.GenerateFromPassword([]byte(password), 5); err == nil {
		password = string(bytes)
	} else {
		w.WriteHeader(http.StatusInternalServerError)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// save data to database
	err := re.DB.UpdatePassword(password, email)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Password reset successful",
	})
}

func (re *Rest) GetReferrals(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")

	ref, rID, totalTxBonus, err := re.DB.GetReferrals(email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			Referrals:    *ref,
			ReferralID:   rID,
			TotalTxBonus: totalTxBonus,
		},
	})
}

func (re *Rest) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	email := getEmailQueryParam(r, "email")
	password := r.URL.Query().Get("password")

	creds, err := re.DB.GetCredential(email)
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if err = bcrypt.CompareHashAndPassword([]byte(creds.Password), []byte(password)); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// Delete Role
	err = re.DB.DeleteCustomer(email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Customer Deleted Successfully",
	})
}

func (re *Rest) SendEmailVerificationPin(w http.ResponseWriter, r *http.Request) {
	email := getEmailQueryParam(r, "email")

	// Check if there is an already existing account with the email.
	if err := re.DB.CheckCredential(email); err != mongo.ErrNoDocuments {
		// w.WriteHeader(http.StatusConflict)
		re.writeJSON(w, Response{
			Status:     "409",
			StatusCode: http.StatusConflict,
			Message:    "Account already exist with this email",
		})
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// generate 4 digit pin
	pin, err := GenerateRandomPin()
	if err != nil {
		fmt.Println("Error generating PIN:", err)
		return
	}

	// cache it on server
	ok := re.Cache.SetResetPin(email, pin, time.Minute*10)
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// send pin to client via email
	resStatus, err := re.Email.SendVerificationPinEmail(email, pin)
	if err != nil || resStatus != 202 {
		re.serviceLogger.Log.Errorln(err)
	}

	// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
	re.writeJSON(w, Response{
		Status:     "200 OK",
		StatusCode: 200,
		Message:    "Email verification pin sent",
	})
}

func (re *Rest) SendReferralRequestVerificationPin(w http.ResponseWriter, r *http.Request) {
	email := getEmailQueryParam(r, "email")
	refID := r.FormValue("refID")

	// generate 4 digit pin
	pin, err := GenerateRandomPin()
	if err != nil {
		fmt.Println("Error generating PIN:", err)
		return
	}

	// cache it on server
	ok := re.Cache.SetResetPin(refID, pin, time.Minute*10)
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// send pin to client via email
	resStatus, err := re.Email.SendReferralRequestVerificationPinEmail(email, pin)
	if err != nil || resStatus != 202 {
		re.serviceLogger.Log.Errorln(err)
	}

	// w.Header().Add("Access-Control-Allow-Origin", "http://:8080")
	re.writeJSON(w, Response{
		Status:     "200 OK",
		StatusCode: 200,
		Message:    "Verification pin sent",
	})
}

func (re *Rest) WithdrawReferralBonus(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	refID := r.FormValue("refID")
	pin := r.FormValue("pin")

	// retrieve from cache
	if data, ok := re.Cache.GetPasswordResetPin(refID); ok {
		rPin := data.(string)

		// Validate pin
		if pin != rPin {
			re.writeJSON(w, Response{
				Status:     "417 Status Expectation Failed",
				StatusCode: http.StatusExpectationFailed,
				Message:    "Incorrect password reset pin ",
			})
			return
		}
	} else {
		w.WriteHeader(http.StatusInternalServerError)
		re.writeJSON(w, Response{
			Status:     "500 Status Internal Server Error",
			StatusCode: http.StatusInternalServerError,
			Message:    "Status Internal Server Error",
		})
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Error(err)
		return
	}

	// Create a new account.
	ca := new(models.BankAccount)

	ca.BankName = r.PostFormValue("name")
	ca.AccountName = r.PostFormValue("account_name")
	ca.AccountNumber = r.PostFormValue("account_number")

	//! Add referral request to database.
	creds, err := re.DB.GetCredential(email)
	if err != nil {
		re.serviceLogger.Log.Errorln(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Create a new account.
	ref := new(models.Referral)

	ref.Type = "payout"
	ref.Email = email
	ref.ReferralID = refID
	ref.Status = "Pending"

	//Generate referral Tx id
	ref.ID = xid.New().String()

	// Define the offset for the "Africa/Lagos" time zone (+1 hour)
	const lagosOffsetSeconds = 3600 // 1 hour * 60 minutes * 60 seconds
	// Set the default time zone to "Africa/Lagos"
	var lagosTimeZone = time.FixedZone("Africa/Lagos", lagosOffsetSeconds)
	// Then, in your code, you can use time.Now().In(lagosTimeZone) directly:
	ref.Date = time.Now().In(lagosTimeZone)
	ref.ClientAccount = *ca
	ref.TxAmount = creds.ReferralBonusAmount

	// reset referral bonus in database
	if err := re.DB.ResetReferralBonus(email, 0); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	// save referral request to database
	if err := re.DB.AddReferral(*ref); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Message:    "Withdrawal request successful",
	})
}

func (re *Rest) CheckServiceAvailability(w http.ResponseWriter, r *http.Request) {
	val, err := re.DB.GetServiceAvailability()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		re.serviceLogger.Log.Errorln(err)
		return
	}

	re.writeJSON(w, Response{
		Status:     "200",
		StatusCode: http.StatusOK,
		Data: Data{
			ServiceAvailability: val,
		},
	})
}

func (re *Rest) GetBanks(w http.ResponseWriter, r *http.Request) {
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
