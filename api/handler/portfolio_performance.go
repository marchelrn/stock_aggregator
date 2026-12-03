package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/marchelrn/stock_api/contract"
	"github.com/marchelrn/stock_api/dto"
)

func PortfolioPerformance(repo contract.PortfolioPerformanceRepository, quotes contract.YahooService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := getUserID(c)
		if err != nil {
			HandleError(c, err)
			return
		}
		points, err := performancePoints(c.Request.Context(), repo, quotes, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Riwayat kinerja belum dapat dimuat."})
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{"data": points})
	}
}

func performancePoints(ctx context.Context, repo contract.PortfolioPerformanceRepository, quotes contract.YahooService, userID uint) ([]dto.PortfolioPerformancePoint, error) {
	tickers, err := repo.HeldTickers(ctx, userID)
	if err != nil {
		return nil, err
	}
	for len(tickers) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n := min(12, len(tickers))
		_, _, _ = quotes.GetPrices(tickers[:n], false)
		tickers = tickers[n:]
	}
	now := time.Now().In(time.FixedZone("WITA", 8*60*60))
	points, err := repo.List(ctx, userID, now.AddDate(0, 0, -90).Format("2006-01-02"), now.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	live, err := repo.Live(ctx, userID, now)
	if err != nil {
		return nil, err
	}
	return append(points, live...), nil
}
