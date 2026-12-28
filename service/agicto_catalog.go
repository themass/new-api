package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

const (
	agictoCatalogURL     = "https://agicto.com/model"
	agictoAPIBaseURL     = "https://api.agicto.cn"
	agictoMarkupCNY      = 1.0
	agictoSyncTag        = "agicto-sync"
	agictoDefaultChat    = "cs-deepseek-v4-1-flash-1214"
	agictoDefaultOCR     = "qwen3-vl-plus"
	agictoMaxCatalogSize = 8 << 20
)

var agictoWantedVendors = map[string]string{
	"Open AI":   "openai",
	"OpenAI":    "openai",
	"阿里":        "ali",
	"Google":    "google",
	"月之暗面":      "moonshot",
	"豆包":        "doubao",
	"DeepSeek":  "deepseek",
	"智谱":        "zhipu",
	"Anthropic": "anthropic",
}

var (
	agictoRangePriceRe = regexp.MustCompile(`输入价格\s*([0-9.]+)\s*-\s*([0-9.]+)\s*[￥¥]/M.*?输出价格\s*([0-9.]+)\s*-\s*([0-9.]+)\s*[￥¥]/M`)
	agictoUnitPriceRe  = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*[￥¥]\s*/\s*(次|张|秒|分钟|万字)|[￥¥]\s*([0-9]+(?:\.[0-9]+)?)\s*/\s*(次|张|秒|分钟|万字)`)
	agictoAttrInputRe  = regexp.MustCompile(`输入[:：]?\s*[￥¥]?\s*([0-9]+(?:\.[0-9]+)?)\s*/\s*M`)
	agictoAttrOutputRe = regexp.MustCompile(`输出[:：]?\s*[￥¥]?\s*([0-9]+(?:\.[0-9]+)?)\s*/\s*M`)
	agictoAttrPerMRe   = regexp.MustCompile(`(?:[￥¥]\s*([0-9]+(?:\.[0-9]+)?)|([0-9]+(?:\.[0-9]+)?)\s*[￥¥])\s*/\s*M`)
	agictoPeakAllDayRe = regexp.MustCompile(`全天高峰时段\s*(\d{1,2}):00\s*-\s*(\d{1,2}):00`)
	agictoPeakWeekRe   = regexp.MustCompile(`周一到周五高峰时段\s*(.+)`)
	agictoHourRangeRe  = regexp.MustCompile(`(\d{1,2}):00\s*-\s*(\d{1,2}):00`)
)

type agictoCatalogModel struct {
	APIModelName string          `json:"apiModelName"`
	CompanyName  string          `json:"companyName"`
	InputPrice   json.RawMessage `json:"inputPrice"`
	OutputPrice  json.RawMessage `json:"outputPrice"`
	AttrList     []string        `json:"attrList"`
	TypeName     string          `json:"typeName"`
}

type agictoPricedModel struct {
	Name           string
	VendorKey      string
	CompanyName    string
	InputCNY       float64
	OutputCNY      float64
	HasTokenPrice  bool
	UnitCNY        float64
	HasUnitPrice   bool
	Peak           *agictoPeakRule
	BillingExpr    string
	ModelRatio     float64
	CompletionRate float64
	ModelPriceUSD  float64
}

type agictoPeakRule struct {
	OffInputCNY   float64
	PeakInputCNY  float64
	OffOutputCNY  float64
	PeakOutputCNY float64
	AllDay        bool
	WeekdaysOnly  bool
	Windows       [][2]int
}

func fetchAgictoCatalog(catalogURL string) ([]agictoCatalogModel, error) {
	if catalogURL == "" {
		catalogURL = common.GetEnvOrDefaultString("AGICTO_CATALOG_URL", agictoCatalogURL)
	}
	req, err := http.NewRequest(http.MethodGet, catalogURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 new-api-agicto-sync")
	resp, err := agictoHTTPClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("agicto catalog status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, agictoMaxCatalogSize))
	if err != nil {
		return nil, err
	}
	return parseAgictoCatalogHTML(string(body))
}

func fetchAgictoAPIModels(apiBase, key string) (map[string]struct{}, error) {
	if apiBase == "" {
		apiBase = common.GetEnvOrDefaultString("AGICTO_API_BASE", agictoAPIBaseURL)
	}
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(apiBase, "/")+"/v1/models", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := agictoHTTPClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("agicto models status %d", resp.StatusCode)
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	ids := make(map[string]struct{}, len(payload.Data))
	for _, item := range payload.Data {
		if item.ID != "" {
			ids[item.ID] = struct{}{}
		}
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("agicto models list is empty")
	}
	return ids, nil
}

func parseAgictoCatalogHTML(html string) ([]agictoCatalogModel, error) {
	text := strings.ReplaceAll(html, `\"`, `"`)
	needle := `{"apiModelName"`
	seen := map[string]agictoCatalogModel{}
	order := make([]string, 0, 256)
	start := 0
	for {
		idx := strings.Index(text[start:], needle)
		if idx < 0 {
			break
		}
		idx += start
		raw, next, ok := extractJSONObject(text, idx)
		if !ok {
			start = idx + len(needle)
			continue
		}
		start = next
		var model agictoCatalogModel
		if err := json.Unmarshal([]byte(raw), &model); err != nil {
			continue
		}
		name := strings.TrimSpace(model.APIModelName)
		if name == "" {
			continue
		}
		if existing, exists := seen[name]; exists {
			_, existingWanted := agictoWantedVendors[strings.TrimSpace(existing.CompanyName)]
			_, incomingWanted := agictoWantedVendors[strings.TrimSpace(model.CompanyName)]
			if existingWanted && !incomingWanted {
				continue
			}
		} else {
			order = append(order, name)
		}
		seen[name] = model
	}
	if len(order) == 0 {
		return nil, fmt.Errorf("agicto catalog contains no models")
	}
	out := make([]agictoCatalogModel, 0, len(order))
	for _, name := range order {
		out = append(out, seen[name])
	}
	return out, nil
}

func extractJSONObject(text string, start int) (string, int, bool) {
	depth := 0
	inStr := false
	esc := false
	for i := start; i < len(text); i++ {
		ch := text[i]
		if inStr {
			if esc {
				esc = false
				continue
			}
			if ch == '\\' {
				esc = true
				continue
			}
			if ch == '"' {
				inStr = false
			}
			continue
		}
		switch ch {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return text[start : i+1], i + 1, true
			}
		}
	}
	return "", start, false
}

func selectAgictoModels(catalog []agictoCatalogModel, apiModels map[string]struct{}) []agictoPricedModel {
	out := make([]agictoPricedModel, 0, len(catalog))
	for _, item := range catalog {
		vendorKey, ok := agictoWantedVendors[strings.TrimSpace(item.CompanyName)]
		if !ok {
			continue
		}
		name := strings.TrimSpace(item.APIModelName)
		if name == "" {
			continue
		}
		if apiModels != nil {
			if _, exists := apiModels[name]; !exists {
				continue
			}
		}
		priced := priceAgictoModel(item, vendorKey)
		out = append(out, priced)
	}
	return out
}

func priceAgictoModel(item agictoCatalogModel, vendorKey string) agictoPricedModel {
	priced := agictoPricedModel{
		Name:        strings.TrimSpace(item.APIModelName),
		VendorKey:   vendorKey,
		CompanyName: item.CompanyName,
	}
	attrs := strings.Join(item.AttrList, "，")
	if peak := parseAgictoPeakRule(attrs); peak != nil {
		priced.Peak = peak
		priced.HasTokenPrice = true
		priced.InputCNY = markupCNY(peak.PeakInputCNY)
		priced.OutputCNY = markupCNY(peak.PeakOutputCNY)
		priced.BillingExpr = buildAgictoPeakExpr(peak)
		priced.ModelRatio = cnyPerMToModelRatio(priced.InputCNY)
		priced.CompletionRate = completionRatio(priced.InputCNY, priced.OutputCNY)
		return priced
	}

	input, inputOK := parseAgictoNumber(item.InputPrice)
	output, outputOK := parseAgictoNumber(item.OutputPrice)
	if inputOK && input > 0 {
		priced.HasTokenPrice = true
		priced.InputCNY = markupCNY(input)
		if outputOK && output > 0 {
			priced.OutputCNY = markupCNY(output)
		}
		priced.ModelRatio = cnyPerMToModelRatio(priced.InputCNY)
		priced.CompletionRate = completionRatio(priced.InputCNY, priced.OutputCNY)
		priced.BillingExpr = fmt.Sprintf(`tier("base", p * %s + c * %s)`, formatUSD(cnyToUSD(priced.InputCNY)), formatUSD(cnyToUSD(priced.OutputCNY)))
		return priced
	}

	if input, output, ok := parseAgictoAttrTokenPrice(attrs); ok {
		priced.HasTokenPrice = true
		priced.InputCNY = markupCNY(input)
		if output > 0 {
			priced.OutputCNY = markupCNY(output)
		}
		priced.ModelRatio = cnyPerMToModelRatio(priced.InputCNY)
		priced.CompletionRate = completionRatio(priced.InputCNY, priced.OutputCNY)
		priced.BillingExpr = fmt.Sprintf(`tier("base", p * %s + c * %s)`, formatUSD(cnyToUSD(priced.InputCNY)), formatUSD(cnyToUSD(priced.OutputCNY)))
		return priced
	}

	if unit, ok := parseAgictoUnitPrice(attrs); ok {
		priced.HasUnitPrice = true
		priced.UnitCNY = markupCNY(unit)
		priced.ModelPriceUSD = cnyToUSD(priced.UnitCNY)
	}
	return priced
}

func parseAgictoAttrTokenPrice(attrs string) (float64, float64, bool) {
	input := 0.0
	output := 0.0
	if match := agictoAttrInputRe.FindStringSubmatch(attrs); match != nil {
		input = mustFloat(match[1])
	}
	if match := agictoAttrOutputRe.FindStringSubmatch(attrs); match != nil {
		output = mustFloat(match[1])
	}
	if input > 0 {
		if output <= 0 {
			output = input
		}
		return input, output, true
	}
	maxPerM := 0.0
	for _, match := range agictoAttrPerMRe.FindAllStringSubmatch(attrs, -1) {
		raw := match[1]
		if raw == "" {
			raw = match[2]
		}
		price := mustFloat(raw)
		if price > maxPerM {
			maxPerM = price
		}
	}
	if maxPerM > 0 {
		return maxPerM, maxPerM, true
	}
	return 0, 0, false
}

func parseAgictoPeakRule(attrs string) *agictoPeakRule {
	match := agictoRangePriceRe.FindStringSubmatch(attrs)
	if match == nil {
		return nil
	}
	rule := &agictoPeakRule{
		OffInputCNY:   mustFloat(match[1]),
		PeakInputCNY:  mustFloat(match[2]),
		OffOutputCNY:  mustFloat(match[3]),
		PeakOutputCNY: mustFloat(match[4]),
	}
	if peak := agictoPeakAllDayRe.FindStringSubmatch(attrs); peak != nil {
		rule.AllDay = true
		rule.Windows = [][2]int{{atoi(peak[1]), atoi(peak[2])}}
		return rule
	}
	if peak := agictoPeakWeekRe.FindStringSubmatch(attrs); peak != nil {
		rule.WeekdaysOnly = true
		for _, window := range agictoHourRangeRe.FindAllStringSubmatch(peak[1], -1) {
			rule.Windows = append(rule.Windows, [2]int{atoi(window[1]), atoi(window[2])})
		}
		if len(rule.Windows) == 0 {
			rule.Windows = [][2]int{{8, 22}}
		}
		return rule
	}
	rule.AllDay = true
	rule.Windows = [][2]int{{8, 22}}
	return rule
}

func buildAgictoPeakExpr(rule *agictoPeakRule) string {
	peakIn := formatUSD(cnyToUSD(markupCNY(rule.PeakInputCNY)))
	peakOut := formatUSD(cnyToUSD(markupCNY(rule.PeakOutputCNY)))
	offIn := formatUSD(cnyToUSD(markupCNY(rule.OffInputCNY)))
	offOut := formatUSD(cnyToUSD(markupCNY(rule.OffOutputCNY)))
	cond := agictoPeakCondition(rule)
	return fmt.Sprintf(`tier("agicto", (%s) ? (p * %s + c * %s) : (p * %s + c * %s))`, cond, peakIn, peakOut, offIn, offOut)
}

func agictoPeakCondition(rule *agictoPeakRule) string {
	parts := make([]string, 0, len(rule.Windows))
	for _, window := range rule.Windows {
		parts = append(parts, fmt.Sprintf(`(hour("Asia/Shanghai") >= %d && hour("Asia/Shanghai") < %d)`, window[0], window[1]))
	}
	hours := strings.Join(parts, " || ")
	if len(parts) > 1 {
		hours = "(" + hours + ")"
	}
	if rule.WeekdaysOnly {
		return fmt.Sprintf(`(weekday("Asia/Shanghai") >= 1 && weekday("Asia/Shanghai") <= 5 && %s)`, hours)
	}
	return hours
}

func parseAgictoUnitPrice(attrs string) (float64, bool) {
	matches := agictoUnitPriceRe.FindAllStringSubmatch(attrs, -1)
	if len(matches) == 0 {
		return 0, false
	}
	maxPrice := 0.0
	found := false
	for _, match := range matches {
		raw := match[1]
		if raw == "" {
			raw = match[3]
		}
		price := mustFloat(raw)
		if price <= 0 {
			continue
		}
		if !found || price > maxPrice {
			maxPrice = price
			found = true
		}
	}
	return maxPrice, found
}

func parseAgictoNumber(raw json.RawMessage) (float64, bool) {
	text := strings.TrimSpace(string(raw))
	if text == "" || text == "null" || text == `"-"` || text == `""` {
		return 0, false
	}
	text = strings.Trim(text, `"`)
	if text == "-" {
		return 0, false
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

func markupCNY(price float64) float64 {
	if price <= 0 {
		return price
	}
	return price + agictoMarkupCNY
}

func cnyToUSD(cny float64) float64 {
	rate := operation_setting.USDExchangeRate
	if rate <= 0 {
		rate = 7.3
	}
	return cny / rate
}

func cnyPerMToModelRatio(cny float64) float64 {
	return cnyToUSD(cny) / 2
}

func completionRatio(inputCNY, outputCNY float64) float64 {
	if inputCNY <= 0 {
		return 1
	}
	if outputCNY <= 0 {
		return 0
	}
	return outputCNY / inputCNY
}

func formatUSD(v float64) string {
	return strconv.FormatFloat(v, 'f', 6, 64)
}

func mustFloat(text string) float64 {
	value, _ := strconv.ParseFloat(text, 64)
	return value
}

func atoi(text string) int {
	value, _ := strconv.Atoi(text)
	return value
}

func agictoHTTPClient() *http.Client {
	if client := GetHttpClient(); client != nil {
		return client
	}
	return http.DefaultClient
}
