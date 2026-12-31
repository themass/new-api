package common

// FulfillmentSecret guards /api/internal/fulfillment/* (env FULFILLMENT_SECRET).
var FulfillmentSecret = ""

func FulfillmentEnabled() bool {
	return FulfillmentSecret != ""
}