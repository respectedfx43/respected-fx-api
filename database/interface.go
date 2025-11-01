package database

import (
	"rfx/models"
	"time"
)

type Interface interface {
	// Customer
	AddCustomer(*models.Customer) error
	CheckCredential(string) error
	GetCredential(string) (*models.Customer, error)
	ClientOnboarded(string) error
	GetRates() (*[]models.Currency, error)
	AddTransaction(*models.Transaction) error
	GetTransactions(string) (*[]models.Transaction, error)
	GetTransaction(string) (*models.Transaction, error)
	GetProfile(string) (*models.Customer, error)
	UpdateProfile(*models.Customer) error
	UpdatePassword(string, string) error
	UpdatePushTkn(string, string) error
	UpdateTransaction(string, string) error
	DeleteExpiredTx(time.Time) error
	GetProfileByRefID(string) (models.Customer, error)
	AddReferral(models.Referral) error
	GetReferrals(string) (*[]models.Referral, string, float64, error)
	DeleteCustomer(string) error
	DeletePushTkn(string) error
	ResetReferralBonus(string, float64) error
	GetServiceAvailability() (bool, error)
	GetBanks() (models.Banks, error)

	// Admin
	AddAdmin(*models.Admin) error
	GetAdmins() (*[]models.Admin, error)
	CheckAdminCredential(string) error
	GetAdminCredential(string) (*models.Admin, error)
	AddRole(*models.Role) error
	GetRoles() (*[]models.Role, error)
	DeleteRole(string) error
	GetAdminTransactions(int64, int64) (*[]models.Transaction, int64, error)
	GetUserTransactions(string) (*[]models.Transaction, error)
	GetFilteredTransactions(string, string) (*[]models.Transaction, error)
	GetCustomersAdmin(int64, int64) (*[]models.Customer, int64, error)
	GetReferralsAdmin(int64, int64) (*[]models.Referral, int64, error)
	AddCurrency(*models.Currency) error
	GetCurrencies() (*[]models.Currency, error)
	UpdateCurrency(*models.Currency) error
	ApproveTransaction(string, string) error
	TxPaymentConfirmed(string, string) error
	DeclineTransaction(string, string, string) error
	ReopenTransaction(string) error
	GetAdminProfile(string) (*models.Admin, error)
	UpdateAdmin(*models.Admin) error
	UpdateAdminProfile(*models.Admin) error
	AddReferralBonus(string, float64) error
	GetFilteredReferrals(string, string) (*[]models.Referral, error)

	ApproveReferral(string, string) error
	DeclineReferralBonus(string, string, string) error
	ReopenReferral(string) error

	UpdateAdminPassword(string, string) error

	// Blog
	AddBlog(*models.Blog) error
	GetBlogs() (*[]models.Blog, error)

	AddBankAccount(models.Value) error
	EditBankAccount(models.Banks) error
}
