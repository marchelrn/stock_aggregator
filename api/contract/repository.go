package contract

import (
	"context"
	"time"

	"github.com/marchelrn/stock_api/dto"
	"github.com/marchelrn/stock_api/models"
)

type TradeReviewRepository interface {
	List(context.Context, uint, bool) ([]models.TradeReview, error)
	Remember(context.Context, *models.TradeReview) (*models.TradeReview, error)
	Get(context.Context, uint, uint) (*models.TradeReview, error)
	BeginExtraction(context.Context, uint, uint, string, string) error
	EndExtraction(context.Context, uint, uint, string) error
	Draft(context.Context, uint, uint, string, string) error
	Save(context.Context, uint, uint, string, []*models.Transaction) (int, error)
	RecordEmailSentAt(context.Context, uint, uint, time.Time) error
}

type RightExerciseRepository interface {
	Record(context.Context, []models.RightExercise) error
}

type Repository struct {
	Performance   PortfolioPerformanceRepository
	Rights        RightExerciseRepository
	Reviews       TradeReviewRepository
	Stocks        StocksRepository
	Brokers       BrokerRepository
	Transactions  TransactionRepository
	CashMutations CashMutationRepository
	Yahoo         YahooRepository
	Auth          AuthRepository
	PDFTemplates  PDFTemplateRepository
	GmailCache    GmailCacheRepository
}

type PortfolioPerformanceRepository interface {
	HeldTickers(context.Context, uint) ([]string, error)
	Live(context.Context, uint, time.Time) ([]dto.PortfolioPerformancePoint, error)
	List(context.Context, uint, string, string) ([]dto.PortfolioPerformancePoint, error)
	MissingTickers(context.Context, time.Time, time.Time) ([]string, error)
	Capture(context.Context, time.Time, time.Time, time.Time) error
}

type PDFTemplateRepository interface {
	ListActive(context.Context) ([]models.PDFParsingTemplate, error)
}

type GmailCacheRepository interface {
	IsProcessed(ctx context.Context, userID uint, messageID, messageType string) (bool, error)
	MarkProcessed(ctx context.Context, userID uint, messageID, messageType string, tradeCount int) error
	GetProcessedMessageIDs(ctx context.Context, userID uint, messageType string) (map[string]bool, error)
	ClearOldCache(ctx context.Context, olderThan time.Duration) error
}

type AuthRepository interface {
	FindByEmail(email string) (*models.Users, error)
	FindByID(id uint) (*models.Users, error)
	FindByIDFloat64(id float64) (*models.Users, error)
	FindByProviderID(providerID string) (*models.Users, error)
	CreateUser(user *models.Users) (*models.Users, error)
	UpdateUser(user *models.Users) (*models.Users, error)
	// ListGmailSyncCandidates mengembalikan user yang sync Gmail-nya aktif dan
	// masih menyimpan refresh token, dipakai oleh penjadwal sync per jam.
	ListGmailSyncCandidates(ctx context.Context) ([]models.Users, error)
}

type StocksRepository interface {
	GetAllStocks(userID uint, limiter int) ([]models.StockHolding, error)
	GetStocks(userID uint, ticker []string) ([]models.StockHolding, error)
	GetStocksReturnModels(userID uint, ticker []string) (*models.StockHolding, error)
	GetStockByTickerAndBroker(userID uint, ticker string, brokerID int) (*models.StockHolding, error)
	GetStockById(userID uint, id int) (*models.StockHolding, error)
	AddStockData(payload *models.StockHolding) (*models.StockHolding, error)
	UpdateStockData(userID uint, ticker []string, payload *models.StockHolding) (*models.StockHolding, error)
	DeleteStockData(userID uint, stockTicker []string) error
	UpdateStockSector(userID uint, ticker string, sector string) error
	UpdateSectorByTicker(ticker string, sector string) error
}

type BrokerRepository interface {
	GetBrokerById(userID uint, id int) (*models.Broker, error)
	GetBrokerDetails(userID uint, brokerName []string) ([]models.BrokerDetails, error)
	GetAllBrokerHoldings(userID uint) ([]models.StockHolding, error)
	AddBrokerData(payload *models.Broker) (*models.Broker, error)
	DeleteBrokerData(userID uint, brokerName []string) (*models.Broker, error)
	AdvanceCashSync(ctx context.Context, userID uint, brokerID int, started time.Time) error
	GetAllBrokers(userID uint) ([]models.Broker, error)
	GetBrokerByName(userID uint, name string) (*models.Broker, error)
	UpdateBrokerData(userID uint, id int, payload *models.Broker) (*models.Broker, error)
	TransferCash(userID uint, fromID, toID int, amount float64) error
	SetAllocationVisibility(userID uint, id int, hidden bool) error
	SetCashBase(userID uint, id int, cashBase float64, asOf time.Time) (*models.Broker, error)
	GetCashBreakdown(userID uint, id int) (*dto.CashBreakdown, error)
}

type TransactionRepository interface {
	History(ctx context.Context, userID uint, page, size int, search string) (*dto.HistoryPage, error)
	GetTransactions(userID uint, id int) ([]models.Transaction, error)
	GetAllTransactions(userID uint) ([]models.Transaction, error)
	CreateTransactionAndSyncHolding(payload *models.Transaction) (*models.Transaction, error)
	SyncTradeConfirmationBatch(userID uint, trades []*models.Transaction) (int, error)
	CountTransactionsByTicker(userID uint, ticker string) (int64, error)
	DeleteTransaction(userID uint, id int) error
}

type CashMutationRepository interface {
	GetAll(userID uint) ([]models.CashMutation, error)
	SyncCashMutationBatch(userID uint, mutations []*models.CashMutation) (int, error)
}

type YahooRepository interface {
	GetPrice(ticker string) (*models.StockPrice, error)
	GetPrices(tickers []string) (map[string]*models.StockPrice, error)
	GetAllPrices() ([]models.StockPrice, error)
	SavePrice(price *models.StockPrice) error
	UpdateSector(ticker string, sector string) error
}
