package mongo

import (
	"rfx/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (m *MongoDB) AddAdmin(a *models.Admin) error {
	ctx, cancel := getContext()
	defer cancel()

	id := primitive.NewObjectID()

	data := primitive.M{
		"_id":             id,
		"name":            a.Name,
		"phone":           a.Phone,
		"email":           a.Email,
		"password":        a.Password,
		"address":         a.Address,
		"profile_picture": a.ProfilePicture,

		"joined":     a.Joined,
		"status":     a.Status,
		"role":       a.Role,
		"activities": a.Activities,
	}

	database := m.client.Database(RFXDB)
	collection := database.Collection(AdminCLX)
	_, err := collection.InsertOne(ctx, data)
	return err
}

func (m *MongoDB) GetAdmins() (*[]models.Admin, error) {
	ctx, cancel := getContext()
	defer cancel()

	admins := make([]models.Admin, 0)

	database := m.client.Database(RFXDB)
	collection := database.Collection(AdminCLX)

	cur, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return &admins, err
	}

	for cur.Next(ctx) {
		admin := models.Admin{}
		if err = cur.Decode(&admin); err != nil {
			return &admins, err
		}
		admins = append(admins, admin)
	}

	return &admins, err
}

func (m *MongoDB) CheckAdminCredential(email string) error {
	ctx, cancel := getContext()
	defer cancel()

	projection := bson.M{
		"_id": 1,
	}

	creds := new(models.Admin)

	database := m.client.Database(RFXDB)
	collection := database.Collection(AdminCLX)
	err := collection.FindOne(ctx, bson.M{"email": email}, options.FindOne().SetProjection(projection)).Decode(&creds)

	return err
}

func (m *MongoDB) GetAdminCredential(email string) (*models.Admin, error) {
	ctx, cancel := getContext()
	defer cancel()

	projection := bson.M{
		"name":            1,
		"profile_picture": 1,
		"password":        1,
		"is_onboarded":    1,
		"role":            1,
	}

	creds := new(models.Admin)

	database := m.client.Database(RFXDB)
	collection := database.Collection(AdminCLX)

	err := collection.FindOne(ctx, bson.M{"email": email},
		options.FindOne().SetProjection(projection)).Decode(&creds)

	return creds, err
}

func (m *MongoDB) AddRole(r *models.Role) error {
	ctx, cancel := getContext()
	defer cancel()

	id := primitive.NewObjectID()

	data := primitive.M{
		"_id":         id,
		"name":        r.Name,
		"permissions": r.Permissions,
	}

	database := m.client.Database(RFXDB)
	collection := database.Collection(RoleCLX)
	_, err := collection.InsertOne(ctx, data)
	return err
}

func (m *MongoDB) GetRoles() (*[]models.Role, error) {
	ctx, cancel := getContext()
	defer cancel()

	roles := make([]models.Role, 0)

	database := m.client.Database(RFXDB)
	collection := database.Collection(RoleCLX)

	cur, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return &roles, err
	}

	for cur.Next(ctx) {
		role := models.Role{}
		if err = cur.Decode(&role); err != nil {
			return &roles, err
		}
		roles = append(roles, role)
	}

	return &roles, err
}

func (m *MongoDB) DeleteRole(rName string) error {
	ctx, cancel := getContext()
	defer cancel()

	//! check if anyone is still connected to the role and if they are return an error.

	database := m.client.Database(RFXDB)
	collection := database.Collection(RoleCLX)
	_, err := collection.DeleteOne(ctx, bson.M{"name": rName})
	return err
}

func (m *MongoDB) AddCurrency(c *models.Currency) error {
	ctx, cancel := getContext()
	defer cancel()

	id := primitive.NewObjectID()

	data := primitive.M{
		"_id":            id,
		"name":           c.Name,
		"type":           c.Type,
		"buy_rate":       c.BuyRate,
		"sell_rate":      c.SellRate,
		"processing_fee": c.ProcessingFee,
		"bank_fee":       c.BankFee,
		"status":         c.Status,
		"last_update":    c.LastUpdate,
	}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CurrencyCLX)
	_, err := collection.InsertOne(ctx, data)
	return err
}

func (m *MongoDB) GetCurrencies() (*[]models.Currency, error) {
	ctx, cancel := getContext()
	defer cancel()

	currencies := make([]models.Currency, 0)

	database := m.client.Database(RFXDB)
	collection := database.Collection(CurrencyCLX)

	cur, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return &currencies, err
	}

	for cur.Next(ctx) {
		currency := models.Currency{}
		if err = cur.Decode(&currency); err != nil {
			return &currencies, err
		}
		currencies = append(currencies, currency)
	}

	return &currencies, err
}

func (m *MongoDB) UpdateCurrency(c *models.Currency) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"name": c.Name, "type": c.Type}
	update := bson.M{"$set": bson.M{
		"buy_rate":       c.BuyRate,
		"sell_rate":      c.SellRate,
		"processing_fee": c.ProcessingFee,
		"bank_fee":       c.BankFee,
		"status":         c.Status,
		"last_update":    c.LastUpdate,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CurrencyCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) GetAdminTransactions(count, offset int64) (*[]models.Transaction, int64, error) {
	ctx, cancel := getContext()
	defer cancel()

	txs := make([]models.Transaction, 0)

	database := m.client.Database(RFXDB)
	collection := database.Collection(TransactionCLX)

	// Count the documents in the collection
	txCount, err := collection.CountDocuments(ctx, bson.M{"status": bson.M{"$ne": "Submitted"}})
	if err != nil {
		return &txs, 0, err
	}

	// Define options for sorting
	opts := options.Find().SetSort(map[string]int{"date": -1}) // Sort by date field in descending order
	opts.SetLimit(count)
	opts.SetSkip(offset)

	cur, err := collection.Find(ctx, bson.M{"status": bson.M{"$ne": "Submitted"}}, opts)
	if err != nil {
		return &txs, 0, err
	}

	for cur.Next(ctx) {
		tx := models.Transaction{}
		if err = cur.Decode(&tx); err != nil {
			return &txs, 0, err
		}
		txs = append(txs, tx)
	}

	return &txs, txCount, err
}

func (m *MongoDB) GetUserTransactions(email string) (*[]models.Transaction, error) {
	ctx, cancel := getContext()
	defer cancel()

	txs := make([]models.Transaction, 0)

	opts := options.Find().SetSort(map[string]int{"date": -1}) // Sort by date field in descending order

	database := m.client.Database(RFXDB)
	collection := database.Collection(TransactionCLX)

	cur, err := collection.Find(ctx, bson.M{"initiated_by": email}, opts)
	if err != nil {
		return &txs, err
	}

	for cur.Next(ctx) {
		tx := models.Transaction{}
		if err = cur.Decode(&tx); err != nil {
			return &txs, err
		}
		txs = append(txs, tx)
	}

	return &txs, err
}

func (m *MongoDB) GetFilteredTransactions(f, p string) (*[]models.Transaction, error) {
	ctx, cancel := getContext()
	defer cancel()

	txs := make([]models.Transaction, 0)

	database := m.client.Database(RFXDB)
	collection := database.Collection(TransactionCLX)

	filter := bson.M{}

	if f != "" {
		filter["status"] = f
	}

	if p != "" {
		now := time.Now()
		var ft time.Time

		switch p {
		case "Past 12 Hours":
			ft = now.Add(-12 * time.Hour)
		case "Past 24 Hours":
			ft = now.AddDate(0, 0, -1)
		case "Week":
			ft = now.AddDate(0, 0, -7)
		case "Month":
			ft = now.AddDate(0, -1, 0)
		case "Year":
			ft = now.AddDate(-1, 0, 0)
		}
		filter["date"] = bson.M{
			"$gte": ft,
		}
	}

	// Define options for sorting
	opts := options.Find().SetSort(map[string]int{"date": -1}) // Sort by date field in descending order

	cur, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return &txs, err
	}

	for cur.Next(ctx) {
		tx := models.Transaction{}
		if err = cur.Decode(&tx); err != nil {
			return &txs, err
		}
		txs = append(txs, tx)
	}

	return &txs, err
}

func (m *MongoDB) GetCustomersAdmin(count, offset int64) (*[]models.Customer, int64, error) {
	ctx, cancel := getContext()
	defer cancel()

	customers := make([]models.Customer, 0)

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	// Define options for sorting
	opts := options.Find().SetSort(map[string]int{"joined": -1}) // Sort by joined field in descending order
	opts.SetLimit(count)
	opts.SetSkip(offset)

	// Count the documents in the collection
	customersCount, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return &customers, 0, err
	}

	cur, err := collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return &customers, 0, err
	}

	for cur.Next(ctx) {
		customer := models.Customer{}
		if err = cur.Decode(&customer); err != nil {
			return &customers, 0, err
		}
		customers = append(customers, customer)
	}

	return &customers, customersCount, err
}

func (m *MongoDB) GetReferralsAdmin(count, offset int64) (*[]models.Referral, int64, error) {
	ctx, cancel := getContext()
	defer cancel()

	referrals := make([]models.Referral, 0)

	database := m.client.Database(RFXDB)
	collection := database.Collection(ReferralCLX)

	// Define options for sorting
	opts := options.Find().SetSort(map[string]int{"date": -1}) // Sort by joined field in descending order
	opts.SetLimit(count)
	opts.SetSkip(offset)

	// Count the documents in the collection
	referralsCount, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return &referrals, 0, err
	}

	cur, err := collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return &referrals, 0, err
	}

	for cur.Next(ctx) {
		referral := models.Referral{}
		if err = cur.Decode(&referral); err != nil {
			return &referrals, 0, err
		}
		referrals = append(referrals, referral)
	}

	return &referrals, referralsCount, err
}

func (m *MongoDB) ApproveTransaction(txID, email string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"id": txID}
	update := bson.M{"$set": bson.M{
		"status":       "Successful",
		"message":      "",
		"processed_by": email,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(TransactionCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) TxPaymentConfirmed(txID, email string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"id": txID}
	update := bson.M{"$set": bson.M{
		"status":       "Pending",
		"message":      "",
		"processed_by": email,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(TransactionCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) DeclineTransaction(txID, msg, email string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"id": txID}
	update := bson.M{"$set": bson.M{
		"status":       "Declined",
		"message":      msg,
		"processed_by": email,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(TransactionCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) ReopenTransaction(txID string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"id": txID}
	update := bson.M{"$set": bson.M{
		"status":  "Pending",
		"message": "",
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(TransactionCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) GetAdminProfile(email string) (*models.Admin, error) {
	ctx, cancel := getContext()
	defer cancel()

	projection := bson.M{
		"name":            1,
		"email":           1,
		"phone":           1,
		"status":          1,
		"address":         1,
		"profile_picture": 1,
		"activities":      1,
		"role":            1,
		"joined":          1,
	}

	adm := new(models.Admin)

	database := m.client.Database(RFXDB)
	collection := database.Collection(AdminCLX)

	err := collection.FindOne(ctx, bson.M{"email": email},
		options.FindOne().SetProjection(projection)).Decode(&adm)

	return adm, err
}

func (m *MongoDB) UpdateAdmin(a *models.Admin) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"email": a.Email}
	update := bson.M{"$set": bson.M{
		"name":    a.Name,
		"phone":   a.Phone,
		"email":   a.Email,
		"address": a.Address,
		"role":    a.Role,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(AdminCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) UpdateAdminProfile(a *models.Admin) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"email": a.Email}
	update := bson.M{"$set": bson.M{
		"profile_picture": a.ProfilePicture,
		"name":            a.Name,
		"address":         a.Address,
		"email":           a.Email,
		"phone":           a.Phone,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(AdminCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) AddReferralBonus(email string, amount float64) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"email": email}
	update := bson.M{"$inc": bson.M{"referral_bonus_amount": amount}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) GetFilteredReferrals(f, p string) (*[]models.Referral, error) {
	ctx, cancel := getContext()
	defer cancel()

	refs := make([]models.Referral, 0)

	database := m.client.Database(RFXDB)
	collection := database.Collection(ReferralCLX)

	filter := bson.M{}

	if f != "" {
		filter["status"] = f
	}

	if p != "" {
		now := time.Now()
		var ft time.Time

		switch p {
		case "Past 12 Hours":
			ft = now.Add(-12 * time.Hour)
		case "Past 24 Hours":
			ft = now.AddDate(0, 0, -1)
		case "Week":
			ft = now.AddDate(0, 0, -7)
		case "Month":
			ft = now.AddDate(0, -1, 0)
		case "Year":
			ft = now.AddDate(-1, 0, 0)
		}
		filter["date"] = bson.M{
			"$gte": ft,
		}
	}

	// Define options for sorting
	opts := options.Find().SetSort(map[string]int{"date": -1}) // Sort by date field in descending order

	cur, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return &refs, err
	}

	for cur.Next(ctx) {
		ref := models.Referral{}
		if err = cur.Decode(&ref); err != nil {
			return &refs, err
		}
		refs = append(refs, ref)
	}

	return &refs, err
}

func (m *MongoDB) ApproveReferral(refID, email string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"id": refID}
	update := bson.M{"$set": bson.M{
		"status":       "Successful",
		"message":      "",
		"processed_by": email,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(ReferralCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) DeclineReferralBonus(refID, msg, email string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"id": refID}
	update := bson.M{"$set": bson.M{
		"status":       "Declined",
		"message":      msg,
		"processed_by": email,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(ReferralCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) ReopenReferral(refID string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"id": refID}
	update := bson.M{"$set": bson.M{
		"status":  "Pending",
		"message": "",
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(ReferralCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

// Blog
func (m *MongoDB) AddBlog(b *models.Blog) error {
	ctx, cancel := getContext()
	defer cancel()

	id := primitive.NewObjectID()

	data := primitive.M{
		"_id":       id,
		"id":        b.ID,
		"title":     b.Title,
		"summary":   b.Summary,
		"content":   b.Content,
		"timestamp": b.TimeStamp,
	}

	database := m.client.Database(RFXDB)
	collection := database.Collection(BlogCLX)
	_, err := collection.InsertOne(ctx, data)
	return err
}

func (m *MongoDB) GetBlogs() (*[]models.Blog, error) {
	ctx, cancel := getContext()
	defer cancel()

	blogs := make([]models.Blog, 0)

	database := m.client.Database(RFXDB)
	collection := database.Collection(BlogCLX)

	cur, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return &blogs, err
	}

	for cur.Next(ctx) {
		blog := models.Blog{}
		if err = cur.Decode(&blog); err != nil {
			return &blogs, err
		}
		blogs = append(blogs, blog)
	}

	return &blogs, err
}

func (m *MongoDB) AddBankAccount(ba models.Value) error {
	ctx, cancel := getContext()
	defer cancel()

	// Define the filter to locate the document by bank name
	filter := bson.M{"name": "Bank Accounts"}

	id := primitive.NewObjectID()
	// Define the update operation to push the new account details into the 'value' array
	update := bson.M{
		"$push": bson.M{
			"value": bson.M{
				"_id":          id,
				"account_name": ba.AccountName,
				"bank_name":    ba.BankName,
				"usd":          ba.USD,
				"gbp":          ba.GBP,
				"eur":          ba.EUR,
			},
		},
	}

	// Update the document in the collection
	database := m.client.Database(RFXDB)
	collection := database.Collection(ConfigCLX)
	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)
	return err
}

func (m *MongoDB) EditBankAccount(b models.Banks) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"name": "Bank Accounts"}

	update := bson.M{"$set": bson.M{
		"value": b.Value,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(ConfigCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) UpdateAdminPassword(np, email string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"email": email}
	update := bson.M{"$set": bson.M{
		"password": np,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(AdminCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}
