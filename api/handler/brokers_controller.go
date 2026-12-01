package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/marchelrn/stock_api/contract"
	"github.com/marchelrn/stock_api/dto"
	errs "github.com/marchelrn/stock_api/pkg/error"
)

type BrokersController struct {
	service *contract.Service
}

func (c *BrokersController) InitService(svc *contract.Service) {
	c.service = svc
}

func (c *BrokersController) GetBroker(ctx *gin.Context) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	idParam := ctx.Param("id")
	var id int
	_, err = fmt.Sscanf(idParam, "%d", &id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid broker ID"})
		return
	}

	broker, err := c.service.Brokers.GetBroker(userID, id)
	if err != nil {
		ctx.JSON(errs.GetStatusCode(err), gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Success received Broker",
		"data":    broker,
	})
}

func (c *BrokersController) GetAllBrokers(ctx *gin.Context) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	allBrokers, err := c.service.Brokers.GetAllBrokers(userID)
	if err != nil {
		ctx.JSON(errs.GetStatusCode(err), gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Success received all Brokers",
		"data":    allBrokers,
	})
}

func (c *BrokersController) GetBrokersDetails(ctx *gin.Context) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	brokerName := ctx.Param("name")
	brokerNames := strings.Split(brokerName, ",")

	brokerDetails, err := c.service.Brokers.GetBrokersDetails(userID, brokerNames)
	if err != nil {
		ctx.JSON(errs.GetStatusCode(err), gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": brokerDetails.Message,
		"data":    brokerDetails.BrokersData,
	})
}

func (c *BrokersController) GetAllBrokersDetails(ctx *gin.Context) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	brokers, err := c.service.Brokers.GetAllBrokersDetails(userID)
	if err != nil {
		ctx.JSON(errs.GetStatusCode(err), gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Success received all Brokers",
		"data":    brokers,
	})
}

func (c *BrokersController) AddBrokerData(ctx *gin.Context) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	var payload dto.BrokerRequest
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := c.service.Brokers.AddBrokerData(userID, &payload)
	if err != nil {
		ctx.JSON(errs.GetStatusCode(err), gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": response.Message,
		"data":    response.BrokersData,
	})
}

func (c *BrokersController) DeleteBrokerData(ctx *gin.Context) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	brokerName := ctx.Param("name")
	brokerNames := strings.Split(brokerName, ",")

	response, err := c.service.Brokers.DeleteBrokerData(userID, brokerNames)
	if err != nil {
		ctx.JSON(errs.GetStatusCode(err), gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": response.Message,
		"status":  response.StatusCode,
	})
}

func (c *BrokersController) UpdateBrokerData(ctx *gin.Context) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	idParam := ctx.Param("id")
	var id int
	_, err = fmt.Sscanf(idParam, "%d", &id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid broker ID"})
		return
	}

	var payload dto.BrokerRequest
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := c.service.Brokers.UpdateBrokerData(userID, id, &payload)
	if err != nil {
		ctx.JSON(errs.GetStatusCode(err), gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": response.Message,
		"status":  response.StatusCode,
	})
}

func (c *BrokersController) TransferCashBetweenBrokers(ctx *gin.Context) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	var payload dto.TransferCashRequest
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := c.service.Brokers.TransferCashBetweenBrokers(userID, &payload)
	if err != nil {
		ctx.JSON(errs.GetStatusCode(err), gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": response.Message,
		"status":  response.StatusCode,
	})
}

// SetCashBase sets the current cash balance using the server's timestamp.
func (c *BrokersController) SetCashBase(ctx *gin.Context) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	id, ok := parseBrokerIDParam(ctx)
	if !ok {
		return
	}

	var payload dto.SetCashBaseRequest
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := c.service.Brokers.SetCashBase(userID, id, &payload)
	if err != nil {
		ctx.JSON(errs.GetStatusCode(err), gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": response.Message,
		"data":    response.Data,
	})
}

// GetCashBreakdown mengembalikan rincian saldo kas: dasar + event setelah cutoff.
func (c *BrokersController) GetCashBreakdown(ctx *gin.Context) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	id, ok := parseBrokerIDParam(ctx)
	if !ok {
		return
	}

	response, err := c.service.Brokers.GetCashBreakdown(userID, id)
	if err != nil {
		ctx.JSON(errs.GetStatusCode(err), gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": response.Message,
		"data":    response.Data,
	})
}

// parseBrokerIDParam membaca parameter :id sebagai bilangan bulat.
func parseBrokerIDParam(ctx *gin.Context) (int, bool) {
	var id int
	if _, err := fmt.Sscanf(ctx.Param("id"), "%d", &id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid broker ID"})
		return 0, false
	}
	return id, true
}

func (c *BrokersController) SetAllocationVisibility(ctx *gin.Context) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, err)
		return
	}
	id, ok := parseBrokerIDParam(ctx)
	if !ok {
		return
	}
	var payload struct {
		Hidden *bool `json:"hidden_from_allocation_card" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nilai hidden_from_allocation_card harus true atau false."})
		return
	}
	if err := c.service.Brokers.SetAllocationVisibility(userID, id, *payload.Hidden); err != nil {
		HandleError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}
