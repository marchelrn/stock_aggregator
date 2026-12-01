package models

import "time"

// Brokers
type Broker struct {
	LastCashSyncAt       *time.Time `json:"-" gorm:"column:last_cash_sync_at;->"`
	PDFPasswordEncrypted string     `json:"-" gorm:"column:pdf_password_encrypted;not null;default:''"`
	ID                   int        `json:"id"`
	UserID               uint       `json:"user_id" gorm:"column:user_id;index"`
	Name                 string     `json:"name"`
	Cash                 float64    `json:"cash"`
	// CashBase adalah saldo dasar yang di-set manual oleh user.
	// Cash events count only after max(Users.CreatedAt, CashBaseAsOf).
	CashBase     float64    `json:"cash_base"`
	CashBaseAsOf *time.Time `json:"cash_base_as_of"`
	HiddenFromAllocationCard bool       `json:"hidden_from_allocation_card" gorm:"column:hidden_from_allocation_card;default:false"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type BrokerDetails struct {
	Broker
	Stocks []StockHolding `json:"stocks" gorm:"foreignKey:BrokerID;references:ID"`
}

// Stocks
type StockHolding struct {
	Id         int       `json:"stock_id" gorm:"column:id;primaryKey"`
	UserID     uint      `json:"user_id" gorm:"column:user_id;index"`
	Ticker     string    `json:"ticker"`
	Sector     string    `json:"sector" gorm:"column:sector"`
	Lot        int       `json:"lot"`
	AvgPrice   float64   `json:"avg_price"`
	BrokerID   int       `json:"broker_id"`
	BrokerName string    `json:"broker_name"`
	Broker     Broker    `json:"broker" gorm:"foreignKey:BrokerID;references:ID"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	DeletedAt  time.Time `json:"deleted_at" gorm:"-"`
}

type StockPrice struct {
	ObservedAt    *time.Time `json:"-"`
	QuotedAt      *time.Time `json:"quoted_at,omitempty"`
	Stale         bool       `gorm:"-" json:"stale,omitempty"`
	Id            int        `json:"id"`
	Ticker        string     `json:"ticker"`
	Sector        string     `json:"sector" gorm:"column:sector"`
	Price         float64    `json:"price"`
	PreviousClose float64    `json:"previous_close"`
	Change        float64    `json:"change"`
	ChangePercent float64    `json:"change_percent"`
	Currency      string     `json:"currency"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// Cash Mutation (Deposit / Withdrawal)

type CashMutationType string

const (
	CashMutationDeposit  CashMutationType = "DEPOSIT"
	CashMutationWithdraw CashMutationType = "WITHDRAW"
	CashMutationDividend CashMutationType = "DIVIDEND"
)

type CashMutation struct {
	ID           int              `json:"id" gorm:"column:id;primaryKey"`
	UserID       uint             `json:"user_id" gorm:"column:user_id;index"`
	BrokerID     int              `json:"broker_id" gorm:"column:broker_id;index"`
	BrokerName   string           `json:"broker_name" gorm:"column:broker_name"`
	Type         CashMutationType `json:"type" gorm:"column:type"`
	Amount       float64          `json:"amount" gorm:"column:amount"`
	AppliedDelta *float64         `json:"-" gorm:"column:applied_delta"`
	Date         time.Time        `json:"date" gorm:"column:date"`
	// EmailReceivedAt is import metadata only; Date controls cash eligibility.
	EmailReceivedAt *time.Time `json:"email_received_at" gorm:"column:email_received_at"`
	Description     string     `json:"description" gorm:"column:description"`
	RefNo           string     `json:"ref_no" gorm:"column:ref_no"`
	CreatedAt       time.Time  `json:"created_at" gorm:"column:created_at"`
	UpdatedAt       time.Time  `json:"updated_at" gorm:"column:updated_at"`
}

// Transactions

type Transaction struct {
	EmailSentAt *time.Time `json:"email_sent_at,omitempty" gorm:"column:email_sent_at"`
	ReviewedFee bool       `json:"-" gorm:"column:reviewed_fee"`
	Id          int        `json:"transaction_id"`
	UserID      uint       `json:"user_id" gorm:"column:user_id;index"`
	Ticker      string     `json:"ticker"`
	Price       float64    `json:"price"`
	Lot         int        `json:"lot"`
	StockID     int        `json:"stock_id"`
	BrokerID    int        `json:"broker_id"`
	BrokerName  string     `json:"broker_name"`
	Type        Type       `json:"type" gorm:"type:enum('BUY', 'SELL')"`
	Date        time.Time  `json:"date"`
	AmountDone  float64    `json:"amount_done"`
	Tax         float64    `json:"tax"`
	RefNo       string     `json:"ref_no,omitempty" gorm:"column:ref_no"`
}

type Type string

const (
	TypeBuy  Type = "BUY"
	TypeSell Type = "SELL"
)

// Portfolio

type Portfolio struct {
	ID         int             `json:"id"`
	Brokers    []BrokerDetails `json:"brokers"`
	Holdings   []StockHolding  `json:"holdings"`
	Cash       float64         `json:"cash"`
	Invested   float64         `json:"invested"`
	Total      float64         `json:"total"`
	Percentage float64         `json:"percentage"`
}

// Users

type Users struct {
	Id                uint       `json:"id"`
	Email             string     `json:"email"`
	Name              string     `json:"name"`
	Password          *string    `json:"-"`
	AuthProvider      string     `json:"auth_provider"`
	ProviderID        *string    `json:"provider_id"`
	GmailAccessToken  *string    `json:"-" gorm:"column:gmail_access_token"`
	GmailRefreshToken *string    `json:"-" gorm:"column:gmail_refresh_token"`
	GmailTokenExpiry  *time.Time `json:"-" gorm:"column:gmail_token_expiry"`
	GmailSyncEnabled  bool       `json:"gmail_sync_enabled" gorm:"column:gmail_sync_enabled;default:false"`
	LastGmailSyncAt   *time.Time `json:"last_gmail_sync_at" gorm:"column:last_gmail_sync_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DeletedAt         time.Time  `json:"deleted_at" gorm:"index"`
}

// Table Names

func (StockHolding) TableName() string {
	return "stocks"
}

func (Broker) TableName() string {
	return "brokers"
}

func (StockPrice) TableName() string {
	return "stock_prices"
}

func (CashMutation) TableName() string {
	return "cash_mutations"
}
