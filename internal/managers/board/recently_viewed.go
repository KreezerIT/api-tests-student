package board

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"testing"

	client "api-tests-template/internal/client/http/board"

	"github.com/stretchr/testify/require"
)

// GetRecentlyViewed проверяет контракт списка и возвращает объявления из истории
func GetRecentlyViewed(t *testing.T, token string) []Advertisement {
	t.Helper()
	response := client.RecentlyViewed(t, token)
	assertJSON(t, response)
	var result Advertisements
	readResponse(t, response, http.StatusOK, &result)
	require.NotNil(t, result.Items, "GET /recently-viewed: items должен быть массивом, в том числе для пустой истории")
	return result.Items
}

// RecordView записывает просмотр и проверяет пустой ответ 204
func RecordView(t *testing.T, token, id string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"advertisement_id": id})
	require.NoError(t, err, "подготовка POST /recently-viewed: сериализация advertisement_id")
	assertNoContent(t, client.RecordView(t, token, string(body)), "POST /recently-viewed")
}

// ClearRecentlyViewed очищает историю и проверяет пустой ответ 204
func ClearRecentlyViewed(t *testing.T, token string) {
	t.Helper()
	assertNoContent(t, client.ClearRecentlyViewed(t, token), "DELETE /recently-viewed")
}

// RecentlyViewedError проверяет HTTP-статус и контракт ошибки истории
func RecentlyViewedError(t *testing.T, response *http.Response, status int) APIError {
	t.Helper()
	assertJSON(t, response)
	return assertError(t, response, status)
}

// assertJSON проверяет тип содержимого до разбора ответа
func assertJSON(t *testing.T, response *http.Response) {
	t.Helper()
	require.NotNil(t, response, "API истории: сервер не вернул HTTP-ответ")
	t.Cleanup(func() { _ = response.Body.Close() })
	mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	require.NoError(t, err, "API истории: некорректный Content-Type")
	require.Equal(t, "application/json", mediaType, "API истории: ожидается JSON-ответ")
}

// assertNoContent проверяет статус и отсутствие тела у успешной операции
func assertNoContent(t *testing.T, response *http.Response, operation string) {
	t.Helper()
	require.NotNil(t, response, "%s: сервер не вернул HTTP-ответ", operation)
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err, "%s: чтение тела ответа", operation)
	require.Equal(t, http.StatusNoContent, response.StatusCode, "%s: неожиданный статус, тело: %s", operation, body)
	require.Empty(t, body, "%s: ответ 204 не должен содержать тело", operation)
}
