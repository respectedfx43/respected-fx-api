package admin

import (
	"rfx/api/admin/middleware"
	mw "rfx/api/middleware"
	"rfx/core/rest"
	"rfx/core/websocket"
	"rfx/database/mediabase"
	"rfx/log"

	"github.com/gorilla/mux"
)

//! Solution for websocket & RBAC - use http for all request so that RBAC can work then when a user request transaction check if they have access then while thy on that page upgrade the connection and use websocket.

func Route(ar *mux.Router, rest *rest.Rest, websocket *websocket.Websocket, secret string, mediabaseIf mediabase.Interface, serviceLogger log.SLoger) {

	ar.Methods("POST").Path("/login").HandlerFunc(rest.AdminLogin)

	// ~ Transactions
	transactions := ar.PathPrefix("/transactions").Subrouter()

	// !Needs to be realtime
	transactionsQuery := transactions.PathPrefix("/query").Subrouter()
	transactionsQuery.Use(middleware.RBAC(secret, "transactions", "query", serviceLogger))
	transactionsQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetAdminTransactions)
	transactionsQuery.Methods("GET", "OPTIONS").Path("/userTransactions").HandlerFunc(rest.GetUserTransactions)
	transactionsQuery.Methods("GET", "OPTIONS").Path("/filterTransactions").HandlerFunc(rest.GetFilteredTransactions)
	transactionsQuery.Methods("GET", "OPTIONS").Path("/connect").HandlerFunc(websocket.Connect)

	transactionsMutation := transactions.PathPrefix("/mutate").Subrouter()
	transactionsMutation.Use(middleware.RBAC(secret, "transactions", "mutate", serviceLogger))
	transactionsMutation.Methods("PUT", "OPTIONS").Path("/approve").HandlerFunc(rest.ApproveTransaction)
	transactionsMutation.Methods("PUT", "OPTIONS").Path("/paymentConfirmed").HandlerFunc(rest.PaymentConfirmed)
	transactionsMutation.Methods("PUT", "OPTIONS").Path("/decline").HandlerFunc(rest.DeclineTransaction)
	transactionsMutation.Methods("PUT", "OPTIONS").Path("/reopen").HandlerFunc(rest.ReopenTransaction)

	// ~ Currencies
	currencies := ar.PathPrefix("/currencies").Subrouter()
	//Query
	currenciesQuery := currencies.PathPrefix("/query").Subrouter()
	currenciesQuery.Use(middleware.RBAC(secret, "currencies", "query", serviceLogger))
	currenciesQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetCurrencies)
	currenciesQuery.Methods("GET", "OPTIONS").Path("/bank_accounts").HandlerFunc(rest.GetBankAccounts)

	//Mutate
	currenciesMutate := currencies.PathPrefix("/mutate").Subrouter()
	currenciesMutate.Use(middleware.RBAC(secret, "currencies", "mutate", serviceLogger))
	currenciesMutate.Methods("POST", "OPTIONS").Path("/add").HandlerFunc(rest.AddCurrency)
	currenciesMutate.Methods("PUT", "OPTIONS").Path("/update").HandlerFunc(rest.EditCurrency)
	currenciesMutate.Methods("POST", "OPTIONS").Path("/add_bank_account").HandlerFunc(rest.AddBankAccount)
	currenciesMutate.Methods("PUT", "OPTIONS").Path("/edit_bank_account").HandlerFunc(rest.EditBankAccount)
	// currenciesMutate.Methods("POST", "OPTIONS").Path("/delete").HandlerFunc(rest.DeleteRole)

	// ~ Roles
	roles := ar.PathPrefix("/roles").Subrouter()
	//Query
	rolesQuery := roles.PathPrefix("/query").Subrouter()
	rolesQuery.Use(middleware.RBAC(secret, "roles", "query", serviceLogger))
	rolesQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetRoles)

	//Mutate
	rolesMutate := roles.PathPrefix("/mutate").Subrouter()
	rolesMutate.Use(middleware.RBAC(secret, "roles", "mutate", serviceLogger))
	rolesMutate.Methods("POST", "OPTIONS").Path("/add").HandlerFunc(rest.AddRole)
	rolesMutate.Methods("POST", "OPTIONS").Path("/delete").HandlerFunc(rest.DeleteRole)

	// ~ Admins
	admins := ar.PathPrefix("/admins").Subrouter()
	//Query
	adminsQuery := admins.PathPrefix("/query").Subrouter()
	adminsQuery.Use(middleware.RBAC(secret, "admins", "query", serviceLogger))
	adminsQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetAdmins)

	//Mutate
	adminsMutate := admins.PathPrefix("/mutate").Subrouter()
	adminsMutate.Use(middleware.RBAC(secret, "admins", "mutate", serviceLogger))
	adminsMutate.Methods("POST", "OPTIONS").Path("/add").HandlerFunc(rest.AddAdmin)
	adminsMutate.Methods("PUT", "OPTIONS").Path("/update").HandlerFunc(rest.UpdateAdmin)
	// rolesMutate.Methods("POST").Path("/delete").HandlerFunc(rest.DeleteRole)

	// ~ Customers
	customers := ar.PathPrefix("/customers").Subrouter()
	//Query
	customersQuery := customers.PathPrefix("/query").Subrouter()
	customersQuery.Use(middleware.RBAC(secret, "customers", "query", serviceLogger))
	customersQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetCustomers)

	// ~ Profile
	profile := ar.PathPrefix("/profile").Subrouter()

	//Query
	profileQuery := profile.PathPrefix("/query").Subrouter()
	profileQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetAdminProfile)

	//Mutate
	profileMutate := profile.PathPrefix("/mutate").Subrouter()
	profileMutate.Use(mw.HandleUpload(mediabaseIf, serviceLogger))
	profileMutate.Methods("PUT", "OPTIONS").Path("/update").HandlerFunc(rest.UpdateAdminProfile)
	profileMutate.Methods("PUT", "OPTIONS").Path("/updatePassword").HandlerFunc(rest.UpdateAdminPassword)

	// ~ Referrals
	referrals := ar.PathPrefix("/referrals").Subrouter()
	//Query
	referralsQuery := referrals.PathPrefix("/query").Subrouter()
	referralsQuery.Use(middleware.RBAC(secret, "customers", "query", serviceLogger))
	referralsQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetReferralsAdmin)
	referralsQuery.Methods("GET", "OPTIONS").Path("/filter").HandlerFunc(rest.GetFilteredReferrals)
	//Mutate
	referralsMutation := referrals.PathPrefix("/mutate").Subrouter()
	referralsMutation.Methods("PUT", "OPTIONS").Path("/approve").HandlerFunc(rest.ApproveReferral)
	referralsMutation.Methods("PUT", "OPTIONS").Path("/decline").HandlerFunc(rest.DeclineReferral)
	referralsMutation.Methods("PUT", "OPTIONS").Path("/reopen").HandlerFunc(rest.ReopenReferral)

	// ~ Blogs
	blogs := ar.PathPrefix("/blogs").Subrouter()
	// Query
	blogsQuery := blogs.PathPrefix("/query").Subrouter()
	// blogsQuery.Use(middleware.RBAC(secret, "blogs", "query", serviceLogger))
	blogsQuery.Methods("GET", "OPTIONS").Path("/").HandlerFunc(rest.GetBlogs)
	//Mutate
	blogsMutate := blogs.PathPrefix("/mutate").Subrouter()
	// blogsMutate.Use(middleware.RBAC(secret, "blogs", "mutate", serviceLogger))
	blogsMutate.Methods("POST", "OPTIONS").Path("/add").HandlerFunc(rest.AddBlog)
}

/**

- Scope: Dashboard
- Permissions: Query (View) & Mutations (Edit).

- Scope: Customers (KYC)
- Permissions: Query (View) & Mutations (Edit).

- Scope: Transactions
- Permissions: Query (View) & Mutations (Edit).

- Scope: Currencies
- Permissions: Query (View) & Mutations (Edit).

- Scope: Admins
- Permissions: Query (View) & Mutations (Edit).

- Scope: Roles & Permissions
- Permissions: Query (View) & Mutations (Edit).

- Scope: Referral
- Permissions: Query (View) & Mutations (Edit).

- Scope: Settings
- Permissions: - Permissions: Query (View) & Mutations (Edit).
**/
