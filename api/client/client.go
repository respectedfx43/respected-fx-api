package client

import (
	"rfx/api/client/middleware"
	mw "rfx/api/middleware"
	"rfx/core/rest"
	"rfx/database/mediabase"
	"rfx/log"

	"github.com/gorilla/mux"
)

func Route(client *mux.Router, rest *rest.Rest, secret string, mediabaseIf mediabase.Interface, serviceLogger log.SLoger) {
	// Login & Signup
	client.Methods("POST").Path("/login").HandlerFunc(rest.ClientLogin)
	client.Methods("GET", "OPTIONS").Path("/logout").HandlerFunc(rest.ClientLogout)
	client.Methods("POST").Path("/signup").HandlerFunc(rest.ClientSignup)

	client.Methods("GET").Path("/getBankList").HandlerFunc(rest.GetBankList)
	client.Methods("GET").Path("/checkServiceAvailability").HandlerFunc(rest.CheckServiceAvailability)
	client.Methods("GET").Path("/getBankAccounts").HandlerFunc(rest.GetBanks)
	client.Methods("GET").Path("/resolveAccountNumber").HandlerFunc(rest.ResolveAccountNumber)
	client.Methods("GET").Path("/resolveBVN").HandlerFunc(rest.ResolveBVN)
	client.Methods("GET").Path("/sendPasswordResetPin").HandlerFunc(rest.SendPasswordResetPin)
	client.Methods("GET").Path("/confirmPasswordResetPin").HandlerFunc(rest.ConfirmPasswordResetPin)
	client.Methods("POST").Path("/resetPassword").HandlerFunc(rest.ResetPassword)

	// client.Methods("POST").Path("/validateTx").HandlerFunc(rest.ValidateTxWebhook)
	client.Methods("POST").Path("/validateTx").HandlerFunc(rest.ValidateTxWebhookFW)
	client.Methods("GET").Path("/sendEmailVerificationPin").HandlerFunc(rest.SendEmailVerificationPin)
	client.Methods("GET").Path("/sendReferralRequestVerificationPin").HandlerFunc(rest.SendReferralRequestVerificationPin)

	// Rates
	rate := client.PathPrefix("/rates").Subrouter()
	// rate.Use(middleware.Authorization(secret, rest.DB, serviceLogger))
	rate.Methods("GET", "OPTIONS").Path("/query").HandlerFunc(rest.GetRates)

	// Transactions
	transaction := client.PathPrefix("/transactions").Subrouter()
	transaction.Use(middleware.Authorization(secret, rest.DB, serviceLogger))

	transactionMutate := transaction.PathPrefix("/mutate").Subrouter()
	transactionMutate.Use(mw.HandleUpload(mediabaseIf, serviceLogger))
	transactionMutate.Methods("POST", "OPTIONS").Path("/add").HandlerFunc(rest.CreateTx)

	transactionQuery := transaction.PathPrefix("/get").Subrouter()
	transactionQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetTxs)
	transactionQuery.Methods("GET", "OPTIONS").Path("/byID").HandlerFunc(rest.GetTx)
	transactionQuery.Methods("GET", "OPTIONS").Path("/checkout_url").HandlerFunc(rest.GetCheckoutURL)

	// Client
	pf := client.PathPrefix("/client").Subrouter()
	pf.Use(middleware.Authorization(secret, rest.DB, serviceLogger))
	pf.Methods("POST", "OPTIONS").Path("/onboarded").HandlerFunc(rest.ClientOnboarded)

	// Uploads & signature
	sn := client.PathPrefix("/signature").Subrouter()
	sn.Use(middleware.Authorization(secret, rest.DB, serviceLogger))
	sn.Methods("GET", "OPTIONS").Path("/get").HandlerFunc(rest.GetSignature)

	// Profile
	profile := client.PathPrefix("/profile").Subrouter()
	profile.Use(middleware.Authorization(secret, rest.DB, serviceLogger))

	profileQuery := profile.PathPrefix("/query").Subrouter()
	profileQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetProfile)
	profileQuery.Methods("GET", "OPTIONS").Path("/delete").HandlerFunc(rest.DeleteCustomer)

	profileMutate := profile.PathPrefix("/mutate").Subrouter()
	profileMutate.Use(mw.HandleUpload(mediabaseIf, serviceLogger))
	profileMutate.Methods("PUT", "OPTIONS").Path("/update").HandlerFunc(rest.UpdateProfile)
	profileMutate.Methods("PUT", "OPTIONS").Path("/updatePassword").HandlerFunc(rest.UpdatePassword)

	// ~ Referrals
	referrals := client.PathPrefix("/referrals").Subrouter()
	referrals.Use(middleware.Authorization(secret, rest.DB, serviceLogger))
	//Query
	referralsQuery := referrals.PathPrefix("/query").Subrouter()
	referralsQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetReferrals)

	referralMutate := referrals.PathPrefix("/mutate").Subrouter()
	referralMutate.Methods("POST", "OPTIONS").Path("/withdraw").HandlerFunc(rest.WithdrawReferralBonus)

	// ~ Blogs
	blogs := client.PathPrefix("/blogs").Subrouter()
	// blogs.Use(middleware.Authorization(secret, rest.DB, serviceLogger))
	// Query
	blogsQuery := blogs.PathPrefix("/query").Subrouter()
	blogsQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetBlogs)
}
