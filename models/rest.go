package models

import (
	"time"
)

type Admin struct {
	Status         string `json:"status,omitempty" bson:"status"`
	Name           string `json:"name,omitempty" bson:"name"`
	Phone          string `json:"phone,omitempty" bson:"phone"`
	Email          string `json:"email,omitempty" bson:"email"`
	Password       string `json:"password,omitempty" bson:"password"`
	Address        string `json:"address" bson:"address"`
	ProfilePicture string `json:"profile_picture" bson:"profile_picture"`

	Role       Role       `json:"role,omitempty" bson:"role"`
	Joined     string     `json:"joined,omitempty" bson:"joined"`
	Activities []Activity `json:"activities" bson:"activities"`
}

type Activity struct {
	Name      string `json:"name,omitempty"`
	TimeStamp string `json:"time_stamp,omitempty"`
}

type Role struct {
	Name        string                     `json:"name,omitempty"` // Admin, Super Admin & Manager
	Permissions map[string]map[string]bool `json:"permissions,omitempty"`
}

type Customer struct {
	Status              string        `json:"status,omitempty" bson:"status"`
	FullName            string        `json:"full_name,omitempty" bson:"full_name"`
	Phone               string        `json:"phone,omitempty" bson:"phone"`
	Address             string        `json:"address" bson:"address"`
	DateOfBirth         string        `json:"date_of_birth" bson:"date_of_birth"`
	Email               string        `json:"email,omitempty" bson:"email"`
	Password            string        `json:"password,omitempty" bson:"password"`
	BankAccounts        []BankAccount `json:"bank_accounts,omitempty" bson:"bank_accounts"`
	IsOnboarded         bool          `json:"is_onboarded,omitempty" bson:"is_onboarded"`
	ProfilePicture      string        `json:"profile_picture" bson:"profile_picture"`
	ValidID             string        `json:"valid_id" bson:"valid_id"`
	ProofOfAddress      string        `json:"proof_of_address" bson:"proof_of_address"`
	ReferalID           string        `json:"referal_id" bson:"referal_id"`
	ReferralBonusAmount float64       `json:"referral_bonus_amount" bson:"referral_bonus_amount"`
	RefererID           string        `json:"referer_id" bson:"referer_id"`

	BVN           string `json:"bvn" bson:"bvn"`
	Tin           string `json:"tin" bson:"tin"`
	SourceOfFunds string `json:"source_of_funds" bson:"source_of_funds"`

	PushTkn string `json:"push_tkn" bson:"push_tkn"`

	Joined time.Time `json:"joined,omitempty" bson:"joined"`

	// Recent activites comprices of login,
	Activities          []Activity `json:"activities" bson:"activities"`
	NotificationHistoty []string   `json:"notification_history" bson:"notification_history"`
}

type BankAccount struct {
	ID            string `json:"id,omitempty" bson:"id"`
	BankName      string `json:"name,omitempty" bson:"name"`
	AccountName   string `json:"account_name,omitempty" bson:"account_name"`
	AccountNumber string `json:"account_number,omitempty" bson:"account_number"`
}

type Transaction struct {
	ID string `json:"id,omitempty" bson:"id"`

	Buy   string  `json:"buy,omitempty" bson:"buy"`
	Sell  string  `json:"sell,omitempty" bson:"sell"`
	Total float64 `json:"total,omitempty" bson:"total"`

	// Note: Rate currency is determined by the "Buy" currency.
	Rate          float64     `json:"rate,omitempty" bson:"rate"`
	Amount        float64     `json:"amount,omitempty" bson:"amount"`
	RFXAccount    BankAccount `json:"rfx_account" bson:"rfx_account"`
	ClientAccount BankAccount `json:"client_account" bson:"client_account"`
	ProcessingFee float64     `json:"processing_fee" bson:"processing_fee"`
	BankFee       float64     `json:"bank_fee,omitempty" bson:"bank_fee"`

	//Proof of payment holds the link to an image of the transaction successfull.
	ProofOfPayment string `json:"proof_of_payment" bson:"proof_of_payment"`

	// Bank deposit, mobile transfer
	PaymentType string    `json:"payment_type" bson:"payment_type"`
	Date        time.Time `json:"date,omitempty" bson:"date"`
	Status      string    `json:"status,omitempty" bson:"status"`
	Message     string    `json:"message" bson:"message"`
	// This will be the email of the customer that initiated the transaction.
	InitiatedBy string `json:"initiated_by" bson:"initiated_by"`
	// This will be the email of the admin that processed the transaction.
	ProcessedBy          string `json:"processed_by" bson:"processed_by"`
	PurposeOfTransaction string `json:"purpose_of_transaction" bson:"purpose_of_transaction"`
}

// USD, EUR, GBP, NGN
type Currency struct {
	Name string `json:"name,omitempty" bson:"name"`
	// e.g. cash & inflow.
	Type          string  `json:"type,omitempty" bson:"type"`
	BuyRate       float64 `json:"buy_rate,omitempty" bson:"buy_rate"`
	SellRate      float64 `json:"sell_rate,omitempty" bson:"sell_rate"`
	ProcessingFee float64 `json:"processing_fee,omitempty" bson:"processing_fee"`
	BankFee       float64 `json:"bank_fee,omitempty" bson:"bank_fee"`
	Status        string  `json:"status,omitempty" bson:"status"`
	LastUpdate    string  `json:"last_update,omitempty" bson:"last_update"`
}

type Referral struct {
	ID string `json:"id,omitempty" bson:"id"`
	// e.g. payin & payout request.
	Type          string      `json:"type,omitempty" bson:"type"`
	Email         string      `json:"email" bson:"email"`
	ReferralID    string      `json:"referral_id" bson:"referral_id"`
	TxID          string      `json:"tx_id" bson:"tx_id"`
	TxAmount      float64     `json:"tx_amount" bson:"tx_amount"`
	ClientAccount BankAccount `json:"client_account" bson:"client_account"`
	Status        string      `json:"status,omitempty" bson:"status"`
	Message       string      `json:"message" bson:"message"`
	Date          time.Time   `json:"date" bson:"date"`
	ProcessedBy   string      `json:"processed_by" bson:"processed_by"`
}

type ServiceAvailability struct {
	Name  string `json:"name,omitempty" bson:"name"`
	Value bool   `json:"value,omitempty" bson:"value"`
}

type Banks struct {
	Name  string  `json:"name,omitempty" bson:"name"`
	Value []Value `json:"value,omitempty" bson:"value"`
}

type Value struct {
	AccountName string `json:"account_name,omitempty" bson:"account_name"`
	BankName    string `json:"bank_name,omitempty" bson:"bank_name"`
	USD         string `json:"usd,omitempty" bson:"usd"`
	GBP         string `json:"gbp,omitempty" bson:"gbp"`
	EUR         string `json:"eur,omitempty" bson:"eur"`
	NGN         string `json:"ngn,omitempty" bson:"ngn"`
}

type Blog struct {
	ID            string    `json:"id,omitempty" bson:"id"`
	Title         string    `json:"title,omitempty" bson:"title"`
	FeaturedImage string    `json:"featured_image,omitempty" bson:"featured_image"`
	Summary       string    `json:"summary,omitempty" bson:"summary"`
	Content       string    `json:"content,omitempty" bson:"content"`
	TimeStamp     time.Time `json:"timestamp,omitempty" bson:"timestamp"`
}
