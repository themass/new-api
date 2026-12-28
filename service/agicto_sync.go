package service

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
)

type AgictoSyncSummary struct {
	CatalogModels int            `json:"catalog_models"`
	SyncedModels  int            `json:"synced_models"`
	Vendors       map[string]int `json:"vendors"`
	Channels      []string       `json:"channels"`
	Skipped       []string       `json:"skipped,omitempty"`
}

var agictoVendorChannels = map[string]agictoVendorChannel{
	"openai":    {Name: "openai", Aliases: []string{"openai", "agicto-openai"}},
	"ali":       {Name: "阿里千问", Aliases: []string{"阿里千问", "agicto-ali"}},
	"google":    {Name: "agicto-google", Aliases: []string{"agicto-google", "google"}},
	"moonshot":  {Name: "agicto-moonshot", Aliases: []string{"agicto-moonshot", "月之暗面"}},
	"doubao":    {Name: "agicto-doubao", Aliases: []string{"agicto-doubao", "doubao-seed-2-0-pro-260215", "doubao"}},
	"deepseek":  {Name: "agicto-deepseek", Aliases: []string{"agicto-deepseek"}},
	"zhipu":     {Name: "agicto-zhipu", Aliases: []string{"agicto-zhipu", "智谱"}},
	"anthropic": {Name: "agicto-anthropic", Aliases: []string{"agicto-anthropic", "anthropic"}},
}

type agictoVendorChannel struct {
	Name    string
	Aliases []string
}

func SyncAgictoModels(ctx context.Context) (*AgictoSyncSummary, error) {
	if ctx != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
	}

	channels, err := model.GetAllChannels(0, 0, true, true)
	if err != nil {
		return nil, err
	}
	apiKey, err := findAgictoAPIKey(channels)
	if err != nil {
		return nil, err
	}

	catalog, err := fetchAgictoCatalog("")
	if err != nil {
		return nil, err
	}
	apiModels, err := fetchAgictoAPIModels("", apiKey)
	if err != nil {
		return nil, err
	}
	priced := selectAgictoModels(catalog, apiModels)
	if len(priced) == 0 {
		return nil, fmt.Errorf("no agicto models matched the selected vendors")
	}
	if err := ensureAgictoDefaultsPresent(priced); err != nil {
		return nil, err
	}

	summary := &AgictoSyncSummary{
		CatalogModels: len(catalog),
		SyncedModels:  len(priced),
		Vendors:       map[string]int{},
	}
	byVendor := map[string][]agictoPricedModel{}
	for _, item := range priced {
		byVendor[item.VendorKey] = append(byVendor[item.VendorKey], item)
		summary.Vendors[item.VendorKey]++
		if !item.HasTokenPrice && !item.HasUnitPrice {
			summary.Skipped = append(summary.Skipped, item.Name)
		}
	}

	updatedChannels, err := upsertAgictoChannels(channels, apiKey, byVendor)
	if err != nil {
		return nil, err
	}
	summary.Channels = updatedChannels

	if err := applyAgictoPricing(priced); err != nil {
		return nil, err
	}
	if err := detachOfficialDeepSeekOverlap(channels, byVendor["deepseek"]); err != nil {
		return nil, err
	}

	model.InitChannelCache()
	model.InvalidatePricingCache()
	common.SysLog(fmt.Sprintf("agicto sync completed: models=%d vendors=%v", summary.SyncedModels, summary.Vendors))
	return summary, nil
}

func findAgictoAPIKey(channels []*model.Channel) (string, error) {
	for _, channel := range channels {
		if channel == nil || strings.TrimSpace(channel.Key) == "" {
			continue
		}
		if strings.Contains(strings.ToLower(channel.GetBaseURL()), "agicto.cn") {
			return channel.Key, nil
		}
	}
	return "", fmt.Errorf("no AGICTO channel key found")
}

func ensureAgictoDefaultsPresent(priced []agictoPricedModel) error {
	have := map[string]struct{}{}
	for _, item := range priced {
		have[item.Name] = struct{}{}
	}
	for _, name := range []string{agictoDefaultChat, agictoDefaultOCR} {
		if _, ok := have[name]; !ok {
			return fmt.Errorf("default model %s missing from AGICTO sync set", name)
		}
	}
	return nil
}

func upsertAgictoChannels(channels []*model.Channel, apiKey string, byVendor map[string][]agictoPricedModel) ([]string, error) {
	updated := make([]string, 0, len(byVendor))
	baseURL := common.GetEnvOrDefaultString("AGICTO_API_BASE", agictoAPIBaseURL)
	group := "default"
	for vendor, spec := range agictoVendorChannels {
		models := byVendor[vendor]
		if len(models) == 0 {
			continue
		}
		names := make([]string, 0, len(models))
		for _, item := range models {
			names = append(names, item.Name)
		}
		sort.Strings(names)
		modelList := strings.Join(names, ",")
		existing := findAgictoVendorChannel(channels, spec)
		tag := agictoSyncTag
		remark := "AGICTO auto sync"
		if existing == nil {
			priority := int64(0)
			weight := uint(0)
			autoBan := 1
			channel := &model.Channel{
				Type:        constant.ChannelTypeOpenAI,
				Key:         apiKey,
				Status:      common.ChannelStatusEnabled,
				Name:        spec.Name,
				CreatedTime: common.GetTimestamp(),
				BaseURL:     &baseURL,
				Models:      modelList,
				Group:       group,
				Tag:         &tag,
				Remark:      &remark,
				Priority:    &priority,
				Weight:      &weight,
				AutoBan:     &autoBan,
			}
			if err := channel.Insert(); err != nil {
				return nil, fmt.Errorf("create channel %s: %w", spec.Name, err)
			}
			updated = append(updated, spec.Name)
			continue
		}
		existing.Type = constant.ChannelTypeOpenAI
		existing.Key = apiKey
		existing.Status = common.ChannelStatusEnabled
		existing.Name = spec.Name
		existing.BaseURL = &baseURL
		existing.Models = modelList
		existing.Group = group
		existing.Tag = &tag
		existing.Remark = &remark
		if err := existing.Update(); err != nil {
			return nil, fmt.Errorf("update channel %s: %w", spec.Name, err)
		}
		updated = append(updated, spec.Name)
	}
	sort.Strings(updated)
	return updated, nil
}

func findAgictoVendorChannel(channels []*model.Channel, spec agictoVendorChannel) *model.Channel {
	aliases := map[string]struct{}{spec.Name: {}}
	for _, alias := range spec.Aliases {
		aliases[alias] = struct{}{}
	}
	for _, channel := range channels {
		if channel == nil {
			continue
		}
		if _, ok := aliases[channel.Name]; ok {
			if channel.Name == "deepseek" {
				continue
			}
			return channel
		}
	}
	return nil
}

func detachOfficialDeepSeekOverlap(channels []*model.Channel, deepseekModels []agictoPricedModel) error {
	synced := map[string]struct{}{}
	for _, item := range deepseekModels {
		synced[item.Name] = struct{}{}
	}
	for _, channel := range channels {
		if channel == nil || channel.Name != "deepseek" {
			continue
		}
		if strings.Contains(strings.ToLower(channel.GetBaseURL()), "agicto.cn") {
			continue
		}
		kept := make([]string, 0)
		for _, name := range strings.Split(channel.Models, ",") {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if _, overlap := synced[name]; overlap {
				continue
			}
			kept = append(kept, name)
		}
		channel.Models = strings.Join(kept, ",")
		clearModels := channel.Models == ""
		if clearModels {
			channel.Status = common.ChannelStatusManuallyDisabled
		}
		if err := channel.Update(); err != nil {
			return err
		}
		if clearModels {
			if err := model.DB.Model(channel).Update("models", "").Error; err != nil {
				return err
			}
			if err := model.DB.Where("channel_id = ?", channel.Id).Delete(&model.Ability{}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func applyAgictoPricing(priced []agictoPricedModel) error {
	ratios := ratio_setting.GetModelRatioCopy()
	completions := ratio_setting.GetCompletionRatioCopy()
	prices := ratio_setting.GetModelPriceCopy()
	modes := billing_setting.GetBillingModeCopy()
	exprs := billing_setting.GetBillingExprCopy()

	for _, item := range priced {
		if item.HasTokenPrice {
			ratios[item.Name] = item.ModelRatio
			completions[item.Name] = item.CompletionRate
			delete(prices, item.Name)
			if item.BillingExpr != "" {
				if err := billing_setting.SmokeTestExpr(item.BillingExpr); err != nil {
					return fmt.Errorf("billing expr for %s: %w", item.Name, err)
				}
				modes[item.Name] = billing_setting.BillingModeTieredExpr
				exprs[item.Name] = item.BillingExpr
			}
			continue
		}
		if item.HasUnitPrice {
			prices[item.Name] = item.ModelPriceUSD
			delete(ratios, item.Name)
			delete(completions, item.Name)
			delete(modes, item.Name)
			delete(exprs, item.Name)
		}
	}

	ratioJSON, err := common.Marshal(ratios)
	if err != nil {
		return err
	}
	completionJSON, err := common.Marshal(completions)
	if err != nil {
		return err
	}
	priceJSON, err := common.Marshal(prices)
	if err != nil {
		return err
	}
	modeJSON, err := common.Marshal(modes)
	if err != nil {
		return err
	}
	exprJSON, err := common.Marshal(exprs)
	if err != nil {
		return err
	}
	return model.UpdateOptionsBulk(map[string]string{
		"ModelRatio":                   string(ratioJSON),
		"CompletionRatio":              string(completionJSON),
		"ModelPrice":                   string(priceJSON),
		"billing_setting.billing_mode": string(modeJSON),
		"billing_setting.billing_expr": string(exprJSON),
	})
}
