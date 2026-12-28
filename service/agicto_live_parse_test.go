package service

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseLiveAgictoCatalogFile(t *testing.T) {
	body, err := os.ReadFile("/tmp/agicto-model.html")
	if err != nil {
		t.Skip(err)
	}
	catalog, err := parseAgictoCatalogHTML(string(body))
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(catalog), 200)
	priced := selectAgictoModels(catalog, nil)
	require.GreaterOrEqual(t, len(priced), 150)
	names := map[string]struct{}{}
	for _, item := range priced {
		names[item.Name] = struct{}{}
		require.True(t, item.HasTokenPrice || item.HasUnitPrice, item.Name)
	}
	_, ok := names[agictoDefaultChat]
	require.True(t, ok)
	_, ok = names[agictoDefaultOCR]
	require.True(t, ok)
}
