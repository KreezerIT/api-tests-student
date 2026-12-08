package board

import (
	"net/http"
	"testing"

	client "api-tests-template/internal/client/http/board"

	"github.com/stretchr/testify/require"
)

// CleanupOwnedAdvertisement удаляет только зарегистрированное объявление ожидаемого владельца
func CleanupOwnedAdvertisement(t *testing.T, token, ownerID, id string) {
	t.Helper()
	response := client.Advertisement(t, id)
	require.NotNil(t, response, "очистка %s: не удалось проверить владельца", id)
	if response.StatusCode == http.StatusNotFound {
		response.Body.Close()
		return
	}
	var advertisement Advertisement
	readResponse(t, response, http.StatusOK, &advertisement)
	require.Equal(t, ownerID, advertisement.UserID, "очистка %s: владелец отличается, удаление отменено", id)
	CleanupAdvertisement(t, token, id)
	readResponse(t, client.Advertisement(t, id), http.StatusNotFound, nil)
}
