package public

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetInstrumentsBuildsRequest(t *testing.T) {
	instID := "BTC-USDT"
	client := NewClient(func(_ context.Context, method, path string, params map[string]string, result interface{}) error {
		require.Equal(t, http.MethodGet, method)
		require.Equal(t, "/api/v5/public/instruments", path)
		require.Equal(t, map[string]string{"instType": "SPOT", "instId": "BTC-USDT"}, params)
		return nil
	})

	_, err := client.GetInstruments(context.Background(), "SPOT", nil, nil, &instID)
	require.NoError(t, err)
}

func TestGetMarketDataHistoryBuildsRequestAndDecodes(t *testing.T) {
	family := "BTC-USDT,NEAR-USDT"
	client := NewClient(func(_ context.Context, method, path string, params map[string]string, result interface{}) error {
		require.Equal(t, http.MethodGet, method)
		require.Equal(t, "/api/v5/public/market-data-history", path)
		require.Equal(t, map[string]string{"module": "1", "instType": "SWAP", "dateAggrType": "daily",
			"begin": "1795104000000", "end": "1795104000000", "instFamilyList": family}, params)
		return json.Unmarshal([]byte(`[{"dateAggrType":"daily","totalSizeMB":"2.27","ts":"1796380146508","details":[{"ccy":"","dateRangeStart":"1795104000000","dateRangeEnd":"1795104000000","groupSizeMB":"2.27","instFamily":"NEAR-USDT","instId":"","instType":"SWAP","groupDetails":[{"dateTs":"1795104000000","filename":"NEAR-USDT-SWAP-trades-2026-11-20.zip","sizeMB":"2.27","url":"https://static.okx.com/cdn/okex/traderecords/trades/daily/20261120/NEAR-USDT-SWAP-trades-2026-11-20.zip"}]}]}]`), result)
	})

	got, err := client.GetMarketDataHistory(context.Background(), "1", "SWAP", "daily", "1795104000000", "1795104000000", nil, &family)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "2.27", got[0].TotalSizeMB)
	file := got[0].Details[0].GroupDetails[0]
	require.Equal(t, "NEAR-USDT", got[0].Details[0].InstFamily)
	require.Equal(t, "NEAR-USDT-SWAP-trades-2026-11-20.zip", file.Filename)
	require.Equal(t, "1795104000000", file.DateTS)
}
