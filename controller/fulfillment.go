package controller

import (
	"errors"
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
)

type fulfillmentDeliverRequest struct {
	Channel    string `json:"channel"`
	ExternalID string `json:"external_id"`
	SKU        string `json:"sku"`
	BuyerHint  string `json:"buyer_hint"`
	ItemID     string `json:"item_id"`
	Trigger    string `json:"trigger"`
}

func FulfillmentDeliver(c *gin.Context) {
	var req fulfillmentDeliverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fulfillmentError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	result, err := model.DeliverFulfillment(model.DeliverFulfillmentInput{
		Channel:    req.Channel,
		ExternalID: req.ExternalID,
		SKU:        req.SKU,
		BuyerHint:  req.BuyerHint,
		ItemID:     req.ItemID,
		Trigger:    req.Trigger,
	})
	if err != nil {
		switch {
		case errors.Is(err, model.ErrFulfillmentInvalidRequest):
			fulfillmentError(c, http.StatusBadRequest, "invalid_request", err.Error())
		case errors.Is(err, model.ErrFulfillmentSKUNotFound):
			fulfillmentError(c, http.StatusNotFound, "sku_not_found", err.Error())
		case errors.Is(err, model.ErrFulfillmentOutOfStock):
			fulfillmentError(c, http.StatusConflict, "out_of_stock", err.Error())
		default:
			fulfillmentError(c, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	common.ApiSuccess(c, gin.H{
		"already_delivered": result.AlreadyDelivered,
		"external_id":       result.Order.ExternalID,
		"sku":               result.Order.SKU,
		"code":              result.Order.Code,
		"redeem_url":        result.RedeemURL,
		"message":           result.Message,
	})
}

func FulfillmentListOrders(c *gin.Context) {
	channel := c.Query("channel")
	externalID := c.Query("external_id")
	rows, err := model.SearchFulfillmentOrders(channel, externalID, 20)
	if err != nil {
		fulfillmentError(c, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	common.ApiSuccess(c, rows)
}

func fulfillmentError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"success": false,
		"code":    code,
		"message": message,
	})
}
