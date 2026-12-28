package service

import (
	"encoding/json"
	"testing"

	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/require"
)

func TestParseAgictoCatalogHTMLAndPriceMarkup(t *testing.T) {
	prevRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7.3
	t.Cleanup(func() { operation_setting.USDExchangeRate = prevRate })

	html := `prefix {\"apiModelName\":\"qwen3-vl-plus\",\"companyName\":\"阿里\",\"inputPrice\":0.95,\"outputPrice\":9.5,\"attrList\":[],\"typeName\":\"文本\"} ` +
		`{\"apiModelName\":\"cs-deepseek-v4-1-flash-1214\",\"companyName\":\"DeepSeek\",\"inputPrice\":1.4,\"outputPrice\":5.6,\"attrList\":[\"全天高峰时段8:00-22:00\",\"输入价格0.7-1.4￥/M，输出价格2.8-5.6￥/M\"],\"typeName\":\"文本\"} ` +
		`{\"apiModelName\":\"gpt-image-2\",\"companyName\":\"Open AI\",\"inputPrice\":\"-\",\"outputPrice\":\"-\",\"attrList\":[\"0.3￥/次\"],\"typeName\":\"图像\"} ` +
		`{\"apiModelName\":\"skip-me\",\"companyName\":\"MiniMax\",\"inputPrice\":1,\"outputPrice\":2,\"attrList\":[],\"typeName\":\"文本\"}`

	html += ` {\"apiModelName\":\"glm-4.7\",\"companyName\":\"智谱\",\"inputPrice\":3.6,\"outputPrice\":14.4,\"attrList\":[],\"typeName\":\"文本\"}` +
		` {\"apiModelName\":\"glm-4.7\",\"companyName\":\"无问芯穹\",\"inputPrice\":4,\"outputPrice\":16,\"attrList\":[],\"typeName\":\"文本\"}`

	catalog, err := parseAgictoCatalogHTML(html)
	require.NoError(t, err)
	require.Len(t, catalog, 5)

	priced := selectAgictoModels(catalog, map[string]struct{}{
		"qwen3-vl-plus":               {},
		"cs-deepseek-v4-1-flash-1214": {},
		"gpt-image-2":                 {},
		"skip-me":                     {},
		"glm-4.7":                     {},
	})
	require.Len(t, priced, 4)

	byName := map[string]agictoPricedModel{}
	for _, item := range priced {
		byName[item.Name] = item
	}

	qwen := byName["qwen3-vl-plus"]
	require.True(t, qwen.HasTokenPrice)
	require.InDelta(t, 1.95, qwen.InputCNY, 1e-9)
	require.InDelta(t, 10.5, qwen.OutputCNY, 1e-9)
	require.InDelta(t, (1.95/7.3)/2, qwen.ModelRatio, 1e-9)
	require.InDelta(t, 10.5/1.95, qwen.CompletionRate, 1e-9)
	require.NoError(t, billing_setting.SmokeTestExpr(qwen.BillingExpr))

	deepseek := byName["cs-deepseek-v4-1-flash-1214"]
	require.NotNil(t, deepseek.Peak)
	require.InDelta(t, 2.4, deepseek.InputCNY, 1e-9)
	require.InDelta(t, 6.6, deepseek.OutputCNY, 1e-9)
	require.Contains(t, deepseek.BillingExpr, `hour("Asia/Shanghai")`)
	require.NoError(t, billing_setting.SmokeTestExpr(deepseek.BillingExpr))

	image := byName["gpt-image-2"]
	require.True(t, image.HasUnitPrice)
	require.InDelta(t, 1.3, image.UnitCNY, 1e-9)
	require.InDelta(t, 1.3/7.3, image.ModelPriceUSD, 1e-9)

	tts := priceAgictoModel(agictoCatalogModel{
		APIModelName: "qwen-tts-latest",
		CompanyName:  "豆包",
		InputPrice:   json.RawMessage(`"-"`),
		OutputPrice:  json.RawMessage(`"-"`),
		AttrList:     []string{"语音合成", "输入：¥1.6/M", "输出：¥1.6/M"},
	}, "doubao")
	require.True(t, tts.HasTokenPrice)
	require.InDelta(t, 2.6, tts.InputCNY, 1e-9)
	require.InDelta(t, 2.6, tts.OutputCNY, 1e-9)

	glm := byName["glm-4.7"]
	require.Equal(t, "zhipu", glm.VendorKey)
	require.InDelta(t, 4.6, glm.InputCNY, 1e-9)
}

func TestParseAgictoNumber(t *testing.T) {
	value, ok := parseAgictoNumber(json.RawMessage(`0.95`))
	require.True(t, ok)
	require.Equal(t, 0.95, value)

	_, ok = parseAgictoNumber(json.RawMessage(`"-"`))
	require.False(t, ok)
}

func TestAgictoWeekdayPeakCondition(t *testing.T) {
	rule := parseAgictoPeakRule("周一到周五高峰时段9:00-12:00/14:00-18:00，输入价格1-2￥/M，输出价格4-8￥/M")
	require.NotNil(t, rule)
	require.True(t, rule.WeekdaysOnly)
	require.Equal(t, [][2]int{{9, 12}, {14, 18}}, rule.Windows)
	expr := buildAgictoPeakExpr(rule)
	require.Contains(t, expr, `weekday("Asia/Shanghai")`)
	require.NoError(t, billing_setting.SmokeTestExpr(expr))
}
