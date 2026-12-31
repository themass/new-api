package model

import (
	"errors"
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/system_setting"

	"gorm.io/gorm"
)

var (
	ErrFulfillmentInvalidRequest = errors.New("invalid_request")
	ErrFulfillmentSKUNotFound    = errors.New("sku_not_found")
	ErrFulfillmentOutOfStock     = errors.New("out_of_stock")
)

// FulfillmentOrder binds an external marketplace order to one redemption code.
type FulfillmentOrder struct {
	Id           int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Channel      string `json:"channel" gorm:"type:varchar(32);uniqueIndex:idx_fulfillment_channel_ext"`
	ExternalID   string `json:"external_id" gorm:"type:varchar(128);uniqueIndex:idx_fulfillment_channel_ext"`
	SKU          string `json:"sku" gorm:"type:varchar(32)"`
	RedemptionID int    `json:"redemption_id" gorm:"index"`
	Code         string `json:"code" gorm:"type:char(32)"`
	BuyerHint    string `json:"buyer_hint" gorm:"type:varchar(128)"`
	ItemID       string `json:"item_id" gorm:"type:varchar(64)"`
	Trigger      string `json:"trigger" gorm:"type:varchar(128)"`
	CreatedTime  int64  `json:"created_time" gorm:"bigint"`
}

func GetFulfillmentOrder(channel, externalID string) (*FulfillmentOrder, error) {
	channel = strings.TrimSpace(channel)
	externalID = strings.TrimSpace(externalID)
	if channel == "" || externalID == "" {
		return nil, errors.New("channel and external_id required")
	}
	var row FulfillmentOrder
	err := DB.Where("channel = ? AND external_id = ?", channel, externalID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &row, err
}

type DeliverFulfillmentInput struct {
	Channel    string
	ExternalID string
	SKU        string
	BuyerHint  string
	ItemID     string
	Trigger    string
}

type DeliverFulfillmentResult struct {
	AlreadyDelivered bool
	Order            FulfillmentOrder
	Message          string
	RedeemURL        string
}

func DeliverFulfillment(in DeliverFulfillmentInput) (*DeliverFulfillmentResult, error) {
	in.Channel = strings.TrimSpace(in.Channel)
	in.ExternalID = strings.TrimSpace(in.ExternalID)
	in.SKU = strings.TrimSpace(in.SKU)
	if in.Channel == "" || in.ExternalID == "" || in.SKU == "" {
		return nil, ErrFulfillmentInvalidRequest
	}
	if existing, err := GetFulfillmentOrder(in.Channel, in.ExternalID); err != nil {
		return nil, err
	} else if existing != nil {
		return &DeliverFulfillmentResult{
			AlreadyDelivered: true,
			Order:            *existing,
			Message:          formatFulfillmentMessage(existing.ExternalID, existing.Code, walletRedeemURL()),
			RedeemURL:        walletRedeemURL(),
		}, nil
	}

	link := common.FindPurchaseLinkSKU(in.SKU)
	if link == nil {
		return nil, ErrFulfillmentSKUNotFound
	}
	prefix := strings.TrimSpace(link.NamePrefix)
	if prefix == "" {
		prefix = strings.TrimSpace(link.SKU)
	}

	var result DeliverFulfillmentResult
	err := DB.Transaction(func(tx *gorm.DB) error {
		dup := FulfillmentOrder{}
		if err := tx.Where("channel = ? AND external_id = ?", in.Channel, in.ExternalID).First(&dup).Error; err == nil {
			result.AlreadyDelivered = true
			result.Order = dup
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		redemption, err := claimRedemptionForFulfillment(tx, prefix)
		if err != nil {
			return err
		}
		order := FulfillmentOrder{
			Channel:      in.Channel,
			ExternalID:   in.ExternalID,
			SKU:          in.SKU,
			RedemptionID: redemption.Id,
			Code:         redemption.Key,
			BuyerHint:    strings.TrimSpace(in.BuyerHint),
			ItemID:       strings.TrimSpace(in.ItemID),
			Trigger:      strings.TrimSpace(in.Trigger),
			CreatedTime:  common.GetTimestamp(),
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		result.Order = order
		return nil
	})
	if err != nil {
		return nil, err
	}
	result.RedeemURL = walletRedeemURL()
	result.Message = formatFulfillmentMessage(result.Order.ExternalID, result.Order.Code, result.RedeemURL)
	return &result, nil
}

func claimRedemptionForFulfillment(tx *gorm.DB, namePrefix string) (*Redemption, error) {
	now := common.GetTimestamp()
	var redemption Redemption
	q := lockForUpdate(tx).Model(&Redemption{}).
		Where("status = ?", common.RedemptionCodeStatusEnabled).
		Where("(expired_time = 0 OR expired_time >= ?)", now).
		Where("name LIKE ?", namePrefix+"%").
		Where("id NOT IN (?)",
			tx.Model(&FulfillmentOrder{}).Select("redemption_id").Where("redemption_id > 0"),
		).
		Order("id ASC")
	if err := q.First(&redemption).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrFulfillmentOutOfStock
		}
		return nil, err
	}
	return &redemption, nil
}

func walletRedeemURL() string {
	base := strings.TrimRight(strings.TrimSpace(system_setting.ServerAddress), "/")
	if base == "" {
		return "/wallet"
	}
	return base + "/wallet"
}

func formatFulfillmentMessage(externalID, code, redeemURL string) string {
	return fmt.Sprintf(
		"【gpt.sspacee.com 额度码】\n订单：%s\n兑换码（仅用一次）：%s\n打开 %s → 登录 → 兑换码。\n勿泄露给他人。",
		externalID, code, redeemURL,
	)
}

func SearchFulfillmentOrders(channel, externalID string, limit int) ([]FulfillmentOrder, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	q := DB.Model(&FulfillmentOrder{}).Order("id desc").Limit(limit)
	if channel = strings.TrimSpace(channel); channel != "" {
		q = q.Where("channel = ?", channel)
	}
	if externalID = strings.TrimSpace(externalID); externalID != "" {
		q = q.Where("external_id = ?", externalID)
	}
	var rows []FulfillmentOrder
	err := q.Find(&rows).Error
	return rows, err
}