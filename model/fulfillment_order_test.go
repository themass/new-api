package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/system_setting"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupFulfillmentTestDB(t *testing.T) {
	t.Helper()
	dsn := "file:" + t.Name() + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&Redemption{}, &FulfillmentOrder{}))
	DB = db
	common.PurchaseLinksJSON = `[{"sku":"USD10","label":"10美元","url":"https://example.com","name_prefix":"xy-USD10"}]`
	system_setting.ServerAddress = "https://gpt.sspacee.com"
}

func TestDeliverFulfillment_Idempotent(t *testing.T) {
	setupFulfillmentTestDB(t)
	require.NoError(t, (&Redemption{
		Name:        "xy-USD10-a",
		Key:         "01234567890123456789012345678901",
		Status:      common.RedemptionCodeStatusEnabled,
		Quota:       5000000,
		CreatedTime: common.GetTimestamp(),
	}).Insert())

	r1, err := DeliverFulfillment(DeliverFulfillmentInput{
		Channel: "xianyu", ExternalID: "O-100", SKU: "USD10",
	})
	require.NoError(t, err)
	require.False(t, r1.AlreadyDelivered)
	require.Equal(t, "01234567890123456789012345678901", r1.Order.Code)

	r2, err := DeliverFulfillment(DeliverFulfillmentInput{
		Channel: "xianyu", ExternalID: "O-100", SKU: "USD10",
	})
	require.NoError(t, err)
	require.True(t, r2.AlreadyDelivered)
	require.Equal(t, r1.Order.Code, r2.Order.Code)
}

func TestDeliverFulfillment_OutOfStock(t *testing.T) {
	setupFulfillmentTestDB(t)
	_, err := DeliverFulfillment(DeliverFulfillmentInput{
		Channel: "xianyu", ExternalID: "O-200", SKU: "USD10",
	})
	require.ErrorIs(t, err, ErrFulfillmentOutOfStock)
}