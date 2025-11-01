package mongo

import (
	"rfx/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (m *MongoDB) AddCustomer(c *models.Customer) error {
	ctx, cancel := getContext()
	defer cancel()

	id := primitive.NewObjectID()

	data := primitive.M{
		"_id":                   id,
		"full_name":             c.FullName,
		"phone":                 c.Phone,
		"email":                 c.Email,
		"password":              c.Password,
		"bank_accounts":         c.BankAccounts,
		"is_onboarded":          c.IsOnboarded,
		"profile_picture":       "",
		"joined":                c.Joined,
		"status":                c.Status,
		"push_tkn":              c.PushTkn,
		"activities":            c.Activities,
		"referal_id":            c.ReferalID,
		"referer_id":            c.RefererID,
		"transaction_history":   []string{},
		"referral_bonus_amount": c.ReferralBonusAmount,
	}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)
	_, err := collection.InsertOne(ctx, data)
	return err
}

func (m *MongoDB) GetCredential(email string) (*models.Customer, error) {
	ctx, cancel := getContext()
	defer cancel()

	projection := bson.M{
		"password":              1,
		"is_onboarded":          1,
		"full_name":             1,
		"email":                 1,
		"profile_picture":       1,
		"status":                1,
		"push_tkn":              1,
		"referral_bonus_amount": 1,
	}

	creds := new(models.Customer)

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	err := collection.FindOne(ctx, bson.M{"email": email},
		options.FindOne().SetProjection(projection)).Decode(&creds)

	return creds, err
}

func (m *MongoDB) CheckCredential(email string) error {
	ctx, cancel := getContext()
	defer cancel()

	projection := bson.M{
		"_id": 1,
	}

	creds := new(models.Customer)

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)
	err := collection.FindOne(ctx, bson.M{"email": email}, options.FindOne().SetProjection(projection)).Decode(&creds)

	return err
}

func (m *MongoDB) ClientOnboarded(email string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"email": email}
	update := bson.M{"$set": bson.M{"is_onboarded": true}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) GetRates() (*[]models.Currency, error) {
	ctx, cancel := getContext()
	defer cancel()

	currencies := make([]models.Currency, 0)

	projection := bson.M{
		"_id":            1,
		"name":           1,
		"type":           1,
		"buy_rate":       1,
		"sell_rate":      1,
		"processing_fee": 1,
		"bank_fee":       1,
	}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CurrencyCLX)

	// cur, err := collection.Find(ctx, bson.M{"type": "Online Transfer"}, options.Find().SetProjection(projection))
	// cur, err := collection.Find(ctx, bson.M{"type": "Online Transfer"}, options.Find().SetProjection(projection))

	cur, err := collection.Find(ctx, bson.M{}, options.Find().SetProjection(projection))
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

func (m *MongoDB) AddTransaction(tx *models.Transaction) error {
	ctx, cancel := getContext()
	defer cancel()

	id := primitive.NewObjectID()

	data := primitive.M{
		"_id":                    id,
		"id":                     tx.ID,
		"buy":                    tx.Buy,
		"sell":                   tx.Sell,
		"total":                  tx.Total,
		"rate":                   tx.Rate,
		"amount":                 tx.Amount,
		"rfx_account":            tx.RFXAccount,
		"client_account":         tx.ClientAccount,
		"processing_fee":         tx.ProcessingFee,
		"bank_fee":               tx.BankFee,
		"proof_of_payment":       tx.ProofOfPayment,
		"payment_type":           tx.PaymentType,
		"date":                   tx.Date,
		"status":                 tx.Status,
		"message":                tx.Message,
		"initiated_by":           tx.InitiatedBy,
		"processed_by":           tx.ProcessedBy,
		"purpose_of_transaction": tx.PurposeOfTransaction,
	}

	database := m.client.Database(RFXDB)
	collection := database.Collection(TransactionCLX)

	_, err := collection.InsertOne(ctx, data)
	return err
}

func (m *MongoDB) GetTransactions(email string) (*[]models.Transaction, error) {
	ctx, cancel := getContext()
	defer cancel()

	txs := make([]models.Transaction, 0)

	projection := bson.M{
		"initiated_by": 0,
		"processed_by": 0,
	}

	// Define options for sorting
	opts := options.Find().SetSort(map[string]int{"date": -1}) // Sort by date field in descending order

	database := m.client.Database(RFXDB)
	collection := database.Collection(TransactionCLX)

	cur, err := collection.Find(ctx, bson.M{"initiated_by": email}, options.Find().SetProjection(projection), opts)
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

func (m *MongoDB) GetTransaction(id string) (*models.Transaction, error) {
	ctx, cancel := getContext()
	defer cancel()

	tx := new(models.Transaction)

	database := m.client.Database(RFXDB)
	collection := database.Collection(TransactionCLX)

	err := collection.FindOne(ctx, bson.M{"id": id}).Decode(tx)

	return tx, err
}

func (m *MongoDB) GetProfile(email string) (*models.Customer, error) {
	ctx, cancel := getContext()
	defer cancel()

	projection := bson.M{
		"full_name":     1,
		"email":         1,
		"phone":         1,
		"address":       1,
		"date_of_birth": 1,

		"bvn": 1,
		"tin": 1,

		"profile_picture":  1,
		"valid_id":         1,
		"proof_of_address": 1,
		"source_of_funds":  1,

		"referer_id": 1,
	}

	cus := new(models.Customer)

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	err := collection.FindOne(ctx, bson.M{"email": email},
		options.FindOne().SetProjection(projection)).Decode(&cus)

	return cus, err
}

func (m *MongoDB) UpdateProfile(c *models.Customer) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"email": c.Email}
	update := bson.M{"$set": bson.M{
		"full_name":     c.FullName,
		"email":         c.Email,
		"phone":         c.Phone,
		"address":       c.Address,
		"date_of_birth": c.DateOfBirth,

		"bvn": c.BVN,
		"tin": c.Tin,

		"profile_picture":  c.ProfilePicture,
		"valid_id":         c.ValidID,
		"proof_of_address": c.ProofOfAddress,
		"source_of_funds":  c.SourceOfFunds,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) UpdatePushTkn(email, pushTkn string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"email": email}
	update := bson.M{"$set": bson.M{
		"push_tkn": pushTkn,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) UpdatePassword(np, email string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"email": email}
	update := bson.M{"$set": bson.M{
		"password": np,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) GetServiceAvailability() (bool, error) {
	ctx, cancel := getContext()
	defer cancel()

	sa := new(models.ServiceAvailability)

	database := m.client.Database(RFXDB)
	collection := database.Collection(ConfigCLX)

	err := collection.FindOne(ctx, bson.M{"name": "Service Availability"}).Decode(&sa)

	return sa.Value, err
}

func (m *MongoDB) UpdateTransaction(txID, status string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"id": txID}
	update := bson.M{"$set": bson.M{
		"status": status,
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

func (m *MongoDB) DeleteExpiredTx(threshold time.Time) error {
	ctx, cancel := getContext()
	defer cancel()

	database := m.client.Database(RFXDB)
	collection := database.Collection(TransactionCLX)

	// Define the filter to find documents older than 2 hours
	filter := bson.M{"date": bson.M{"$lt": threshold}, "status": "Submitted"}

	_, err := collection.DeleteMany(ctx, filter)
	return err
}

func (m *MongoDB) GetProfileByRefID(refID string) (models.Customer, error) {
	ctx, cancel := getContext()
	defer cancel()

	projection := bson.M{
		"email": 1,
	}

	cus := new(models.Customer)

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	err := collection.FindOne(ctx, bson.M{"referal_id": refID},
		options.FindOne().SetProjection(projection)).Decode(&cus)

	return *cus, err
}

func (m *MongoDB) AddReferral(r models.Referral) error {
	ctx, cancel := getContext()
	defer cancel()

	id := primitive.NewObjectID()

	data := primitive.M{
		"_id":            id,
		"id":             r.ID,
		"type":           r.Type,
		"tx_id":          r.TxID,
		"referral_id":    r.ReferralID,
		"email":          r.Email,
		"tx_amount":      r.TxAmount,
		"client_account": r.ClientAccount,
		"date":           r.Date,
		"status":         r.Status,
	}

	database := m.client.Database(RFXDB)
	collection := database.Collection(ReferralCLX)
	_, err := collection.InsertOne(ctx, data)
	return err
}

func (m *MongoDB) GetReferrals(email string) (*[]models.Referral, string, float64, error) {
	ctx, cancel := getContext()
	defer cancel()

	referrals := make([]models.Referral, 0)

	database := m.client.Database(RFXDB)
	collection := database.Collection(ReferralCLX)

	// Define options for sorting
	opts := options.Find().SetSort(map[string]int{"date": -1}) // Sort by joined field in descending order

	cur, err := collection.Find(ctx, bson.M{"email": email}, opts)
	if err != nil {
		return &referrals, "", 0, err
	}

	for cur.Next(ctx) {
		referral := models.Referral{}
		if err = cur.Decode(&referral); err != nil {
			return &referrals, "", 0, err
		}
		referrals = append(referrals, referral)
	}

	projection := bson.M{
		"referal_id":            1,
		"referral_bonus_amount": 1,
	}

	cus := new(models.Customer)

	database = m.client.Database(RFXDB)
	collection = database.Collection(CustomerCLX)

	err = collection.FindOne(ctx, bson.M{"email": email},
		options.FindOne().SetProjection(projection)).Decode(&cus)

	if err != nil {
		return &referrals, "", 0, err
	}

	return &referrals, cus.ReferalID, cus.ReferralBonusAmount, err
}

func (m *MongoDB) DeleteCustomer(email string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"email": email}
	update := bson.M{"$set": bson.M{
		"status": "Inactive",
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)
	return err
}

func (m *MongoDB) DeletePushTkn(email string) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"email": email}
	update := bson.M{"$set": bson.M{
		"push_tkn": "",
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)
	return err
}

func (m *MongoDB) ResetReferralBonus(email string, amount float64) error {
	ctx, cancel := getContext()
	defer cancel()

	filter := bson.M{"email": email}
	update := bson.M{"$set": bson.M{
		"referral_bonus_amount": amount,
	}}

	database := m.client.Database(RFXDB)
	collection := database.Collection(CustomerCLX)

	_, err := collection.UpdateOne(
		ctx,
		filter,
		update,
	)

	return err
}

func (m *MongoDB) GetBanks() (models.Banks, error) {
	ctx, cancel := getContext()
	defer cancel()

	bnks := new(models.Banks)

	database := m.client.Database(RFXDB)
	collection := database.Collection(ConfigCLX)

	// cur, err := collection.Find(ctx, bson.M{"type": "Online Transfer"}, options.Find().SetProjection(projection))
	// cur, err := collection.Find(ctx, bson.M{"type": "Online Transfer"}, options.Find().SetProjection(projection))

	err := collection.FindOne(ctx, bson.M{"name": "Bank Accounts"}).Decode(bnks)
	if err != nil {
		return *bnks, err
	}

	return *bnks, err
}
