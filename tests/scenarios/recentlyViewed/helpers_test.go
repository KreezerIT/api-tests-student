package recentlyViewed

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"testing"
	"time"

	client "api-tests-template/internal/client/http/board"
	"api-tests-template/internal/managers/board"

	"github.com/stretchr/testify/require"
)

// historyIDs возвращает ID в порядке выдачи для проверки состава и сортировки
func historyIDs(items []board.Advertisement) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return ids
}

// assertHistory сравнивает всю историю с ожидаемыми ID, включая их порядок
func assertHistory(t *testing.T, token, stage string, ids ...string) {
	t.Helper()
	actual := historyIDs(board.GetRecentlyViewed(t, token))
	require.Equal(t, len(ids), len(actual), "%s: неверное количество элементов items, получены ID %v", stage, actual)
	for i, id := range ids {
		require.Equal(t, id, actual[i], "%s: неверный advertisement.id на позиции %d", stage, i)
	}
}

// assertTimestamp проверяет формат серверной даты без сравнения часов клиента и сервера
func assertTimestamp(t *testing.T, value, field string) {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339Nano, value)
	require.NoError(t, err, "GET /recently-viewed: %s должен содержать дату RFC3339", field)
	require.False(t, parsed.IsZero(), "GET /recently-viewed: %s не должен быть нулевой датой", field)
}

// assertHistoryContents проверяет контракт и данные всех объявлений без учёта порядка
func assertHistoryContents(t *testing.T, token, stage string, expected []board.Advertisement) {
	t.Helper()
	response := client.RecentlyViewed(t, token)
	require.NotNil(t, response, "%s: GET истории должен вернуть HTTP-ответ", stage)
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err, "%s: чтение тела GET истории", stage)
	require.Equal(t, http.StatusOK, response.StatusCode, "%s: GET истории должен вернуть 200; тело: %s", stage, body)
	mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	require.NoError(t, err, "%s: разбор Content-Type GET истории", stage)
	require.Equal(t, "application/json", mediaType, "%s: GET истории должен вернуть JSON", stage)

	var result struct {
		Items []struct {
			ID    *string  `json:"id"`
			Title *string  `json:"title"`
			Price *float64 `json:"price"`
		} `json:"items"`
	}
	require.NoError(t, json.Unmarshal(body, &result), "%s: ожидается JSON-объект с items и полями id/string, title/string, price/number", stage)
	require.NotNil(t, result.Items, "%s: items должен быть массивом, а не null или отсутствующим полем", stage)
	require.Len(t, result.Items, len(expected), "%s: количество объявлений в items", stage)

	remaining := make(map[string]board.Advertisement, len(expected))
	for _, ad := range expected {
		remaining[ad.ID] = ad
	}
	for i, item := range result.Items {
		require.NotNil(t, item.ID, "%s: items[%d].id должен быть строкой, а не null или отсутствующим полем", stage, i)
		require.NotNil(t, item.Title, "%s: items[%d].title должен быть строкой, а не null или отсутствующим полем", stage, i)
		require.NotNil(t, item.Price, "%s: items[%d].price должен быть числом, а не null или отсутствующим полем", stage, i)
		ad, exists := remaining[*item.ID]
		require.True(t, exists, "%s: items[%d].id=%s неожиданный или повторяющийся", stage, i, *item.ID)
		require.Equal(t, ad.Title, *item.Title, "%s: title объявления %s совпадает с подготовленным", stage, ad.ID)
		require.Equal(t, ad.Price, *item.Price, "%s: price объявления %s совпадает с подготовленным", stage, ad.ID)
		delete(remaining, *item.ID)
	}
	require.Empty(t, remaining, "%s: все ожидаемые ID присутствуют в истории", stage)
}
