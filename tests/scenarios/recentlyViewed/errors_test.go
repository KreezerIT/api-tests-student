package recentlyViewed

import (
	"fmt"
	"net/http"
	"testing"

	client "api-tests-template/internal/client/http/board"
	"api-tests-template/internal/managers/board"
	"api-tests-template/tests/fixtures"

	"github.com/stretchr/testify/require"
)

func TestRecentlyViewedInvalidRequest(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"нет тела", ""},
		{"нет advertisement_id", `{}`},
		{"пустой ID", `{"advertisement_id":""}`},
		{"неверный UUID", `{"advertisement_id":"not-a-uuid"}`},
		{"число вместо строки", `{"advertisement_id":123}`},
		{"null вместо ID", `{"advertisement_id":null}`},
		{"массив вместо объекта", `[]`},
		{"повреждённый JSON", `{"advertisement_id":`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			f := fixtures.RecentlyViewed(t)
			ad := f.CreateAdvertisement(false)
			board.RecordView(t, f.Viewer.Token, ad.ID)
			before := board.GetRecentlyViewed(t, f.Viewer.Token)

			// Act
			response := client.RecordView(t, f.Viewer.Token, tc.body)

			// Assert
			board.RecentlyViewedError(t, response, http.StatusBadRequest)
			require.Equal(t, before, board.GetRecentlyViewed(t, f.Viewer.Token), "невалидный запрос %q не меняет сохранённую историю", tc.name)
		})
	}
}

func TestRecentlyViewedMissingAdvertisement(t *testing.T) {
	// Arrange
	f := fixtures.RecentlyViewed(t)
	kept := f.CreateAdvertisement(false)
	missing := f.CreateAdvertisement(false)
	board.RecordView(t, f.Viewer.Token, kept.ID)
	board.DeleteAdvertisement(t, f.Owner.Token, missing.ID)

	// Act
	response := client.RecordView(t, f.Viewer.Token, fmt.Sprintf(`{"advertisement_id":%q}`, missing.ID))

	// Assert
	board.RecentlyViewedError(t, response, http.StatusNotFound)
	assertHistory(t, f.Viewer.Token, "несуществующее объявление не добавляется и не вытесняет сохранённое", kept.ID)
}

func TestRecentlyViewedUnauthorized(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete} {
		for _, token := range []struct{ name, value string }{{"без токена", ""}, {"неверный токен", "invalid-token"}} {
			t.Run(method+"/"+token.name, func(t *testing.T) {
				// Arrange
				f := fixtures.RecentlyViewed(t)
				ad := f.CreateAdvertisement(false)
				board.RecordView(t, f.Viewer.Token, ad.ID)
				otherHistory := f.OtherHistory()
				requestID := ad.ID
				if method == http.MethodPost {
					requestID = f.CreateAdvertisement(false).ID
				}

				// Act
				var response *http.Response
				switch method {
				case http.MethodGet:
					response = client.RecentlyViewed(t, token.value)
				case http.MethodPost:
					response = client.RecordView(t, token.value, fmt.Sprintf(`{"advertisement_id":%q}`, requestID))
				case http.MethodDelete:
					response = client.ClearRecentlyViewed(t, token.value)
				}

				// Assert
				board.RecentlyViewedError(t, response, http.StatusUnauthorized)
				assertHistory(t, f.Viewer.Token, "запрос без авторизации не меняет историю A", ad.ID)
				require.Equal(t, otherHistory, board.GetRecentlyViewed(t, f.Owner.Token), "запрос без авторизации не меняет историю B")
			})
		}
	}
}
