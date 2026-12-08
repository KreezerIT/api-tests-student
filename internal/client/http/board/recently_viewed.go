package board

import (
	"net/http"
	"testing"

	apiRunner "api-tests-template/internal/helpers/api-runner"
)

// RecentlyViewed запрашивает историю текущего пользователя
func RecentlyViewed(t *testing.T, token string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Get("/recently-viewed").Expect(t).End().Response
}

// RecordView отправляет JSON просмотра, включая некорректные тела для негативных тестов
func RecordView(t *testing.T, token, body string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Post("/recently-viewed").
		Header("Content-Type", "application/json").Body(body).Expect(t).End().Response
}

// ClearRecentlyViewed очищает историю текущего пользователя
func ClearRecentlyViewed(t *testing.T, token string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Delete("/recently-viewed").Expect(t).End().Response
}
