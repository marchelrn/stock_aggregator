package contract

import (
	"context"

	"github.com/marchelrn/stock_api/dto"
	"github.com/marchelrn/stock_api/models"
)

type Service struct {
	Performance PortfolioPerformanceRepository
	Stocks      StocksService
	Brokers     BrokersService
	Transaction TransactionService
	Yahoo       YahooService
	Auth        AuthService
	Gmail       GmailService
}

type AuthService interface {
	Register(payload *dto.RegisterRequest) (*dto.AuthResponse, error)
	Login(payload *dto.LoginRequest) (*dto.AuthResponse, error)
	GoogleLogin(code, verifier string) (*dto.AuthResponse, error)
	GetGoogleLoginURL(state, verifier string) string
	StartGmailConnection(userID uint) (*dto.GmailConnectionStart, error)
	CompleteGmailConnection(ctx context.Context, userID uint, request dto.GmailConnectionRequest) error
	GetUserInformation(userID float64) (*dto.UserResponse, error)
}

type GmailService interface {
	SyncTradeConfirmationsContext(context.Context, uint) (*dto.GmailSyncResponse, error)
	ListReviews(context.Context, uint) ([]models.TradeReview, error)
	ReviewDraft(context.Context, uint, uint) (*dto.TradeDraft, error)
	ExtractReview(context.Context, uint, uint, []byte) (*dto.TradeDraft, error)
	ConfirmReview(context.Context, uint, uint, dto.TradeDraft) (int, error)
	SyncTradeConfirmations(userID uint) (*dto.GmailSyncResponse, error)
	SyncTradeConfirmationsFullContext(ctx context.Context, userID uint, brokerName string) (*dto.GmailSyncResponse, error)
	SyncCashMutations(userID uint) (*dto.GmailCashSyncResponse, error)
	SyncCashMutationsContext(ctx context.Context, userID uint, brokerName string) (*dto.GmailCashSyncResponse, error)
	GetCashMutations(userID uint) (*dto.CashMutationsListResponse, error)
	GetSyncStatus(userID uint) (*dto.GmailSyncStatusResponse, error)
}

type StocksService interface {
	GetAllStocks(userID uint, limiter int) (*dto.StocksResponse, error)
	GetStocks(userID uint, stockTicker []string) (*dto.StocksResponse, error)
	AddStockData(userID uint, payload *dto.StocksRequest) (*dto.StocksResponse, error)
	UpdateStock(userID uint, stockTicker []string, payload *dto.StocksRequest) (*dto.StocksResponse, error)
	DeleteStockData(userID uint, stockTicker []string) (*dto.StocksResponse, error)
	SyncStockSectors(userID uint) (*dto.StocksResponse, error)
}

type BrokersService interface {
	GetAllBrokersDetails(userID uint) (*dto.BrokersResponse, error)
	GetBroker(userID uint, id int) (*dto.BasicBrokerResponse, error)
	GetAllBrokers(userID uint) (*dto.BasicBrokersResponse, error)
	GetBrokersDetails(userID uint, brokersName []string) (*dto.BrokersResponse, error)
	AddBrokerData(userID uint, payload *dto.BrokerRequest) (*dto.BrokersResponse, error)
	DeleteBrokerData(userID uint, brokerName []string) (*dto.BasicResponse, error)
	UpdateBrokerData(userID uint, id int, payload *dto.BrokerRequest) (*dto.BasicResponse, error)
	TransferCashBetweenBrokers(userID uint, payload *dto.TransferCashRequest) (*dto.BasicResponse, error)
	SetAllocationVisibility(userID uint, id int, hidden bool) error
	SetCashBase(userID uint, id int, payload *dto.SetCashBaseRequest) (*dto.CashBreakdownResponse, error)
	GetCashBreakdown(userID uint, id int) (*dto.CashBreakdownResponse, error)
}

type TransactionService interface {
	History(ctx context.Context, userID uint, page, size int, search string) (*dto.HistoryPage, error)
	GetTransaction(userID uint, id int) (*dto.TransactionResponse, error)
	GetAllTransactions(userID uint) (*dto.AllTransactionsResponse, error)
	CreateTransaction(userID uint, ticker []string, payload *dto.TransactionRequest) (*dto.TransactionResponse, error)
	DeleteTransaction(userID uint, id int) (*dto.BasicResponse, error)
}

type YahooService interface {
	GetMarket(ctx context.Context, ticker string) (*dto.MarketResponse, error)
	GetPrice(ticker string) (*models.StockPrice, error)
	GetPrices(tickers []string, refresh bool) (prices map[string]*models.StockPrice, failed map[string]string, err error)
	GetAllPrices() ([]models.StockPrice, error)
	GetSector(ticker string) (string, error)
	GetSectors(tickers []string) (map[string]string, error)
}
