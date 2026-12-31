package common

import (
	"encoding/json"
	"strings"
)

// PurchaseLinkItem configures wallet purchase CTA and fulfillment code pool matching.
type PurchaseLinkItem struct {
	SKU         string `json:"sku"`
	Label       string `json:"label"`
	URL         string `json:"url"`
	NamePrefix  string `json:"name_prefix"` // redemption.Name prefix, e.g. xy-USD10
	ItemID      string `json:"item_id,omitempty"`
}

var PurchaseLinksJSON = ""

// ParsePurchaseLinks reads PurchaseLinksJSON; invalid JSON yields nil.
func ParsePurchaseLinks() []PurchaseLinkItem {
	raw := strings.TrimSpace(PurchaseLinksJSON)
	if raw == "" {
		return nil
	}
	var items []PurchaseLinkItem
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil
	}
	return items
}

// FindPurchaseLinkSKU returns the link config for sku or nil.
func FindPurchaseLinkSKU(sku string) *PurchaseLinkItem {
	sku = strings.TrimSpace(sku)
	if sku == "" {
		return nil
	}
	for _, item := range ParsePurchaseLinks() {
		if strings.EqualFold(item.SKU, sku) {
			copy := item
			return &copy
		}
	}
	return nil
}

// PurchaseLinksForWallet omits internal fields for topup/info.
func PurchaseLinksForWallet() []map[string]string {
	links := ParsePurchaseLinks()
	if len(links) == 0 {
		return nil
	}
	out := make([]map[string]string, 0, len(links))
	for _, l := range links {
		if strings.TrimSpace(l.URL) == "" {
			continue
		}
		out = append(out, map[string]string{
			"sku":   l.SKU,
			"label": l.Label,
			"url":   l.URL,
		})
	}
	return out
}