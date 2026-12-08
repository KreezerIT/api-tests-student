package fixtures

import (
	"os"
	"testing"

	authmodels "api-tests-template/internal/managers/auth/models"
	"api-tests-template/internal/managers/board"
	base "api-tests-template/tests"

	"github.com/stretchr/testify/require"
)

type RecentHistory struct {
	Viewer authmodels.LoginOkResponse
	Owner  authmodels.LoginOkResponse
	t      *testing.T
	ids    map[string]bool
}

// RecentlyViewed готовит пустую историю, не удаляя просмотры, оставленные до теста
func RecentlyViewed(t *testing.T) *RecentHistory {
	t.Helper()
	base.SetupSuite()
	require.NotEqual(t, "true", os.Getenv("DEBUG"), "для безопасного прогона отключите DEBUG: HTTP-логи содержат учётные данные")
	viewer := Login(t, "TEST_LOGIN", "TEST_PASSWORD")
	require.Empty(t, board.GetRecentlyViewed(t, viewer.Token), "исходная история TEST_LOGIN непустая: используйте отдельный аккаунт с пустой историей; чужие просмотры не очищаются")
	owner := Login(t, "FAVORITES_OWNER_LOGIN", "FAVORITES_OWNER_PASSWORD")
	require.NotEqual(t, viewer.User.Id, owner.User.Id, "пользователь истории и владелец объявлений должны различаться")
	f := &RecentHistory{Viewer: viewer, Owner: owner, t: t, ids: make(map[string]bool)}
	t.Cleanup(func() { f.clearTestHistory(viewer.Token) })
	return f
}

// OtherHistory готовит непустую историю второго аккаунта, сохраняя исходные просмотры
func (f *RecentHistory) OtherHistory() []board.Advertisement {
	f.t.Helper()
	history := board.GetRecentlyViewed(f.t, f.Owner.Token)
	if len(history) > 0 {
		return history
	}
	ad := f.CreateAdvertisement(true)
	token := f.Owner.Token
	f.t.Cleanup(func() { f.clearTestHistory(token) })
	board.RecordView(f.t, token, ad.ID)
	history = board.GetRecentlyViewed(f.t, token)
	require.Len(f.t, history, 1, "подготовка изоляции: у второго пользователя должен быть один тестовый просмотр")
	require.Equal(f.t, ad.ID, history[0].ID, "подготовка изоляции: ID второго пользователя совпадает с подготовленным")
	return history
}

// clearTestHistory очищает только историю, которая была пустой до теста
func (f *RecentHistory) clearTestHistory(token string) {
	f.t.Helper()
	for _, ad := range board.GetRecentlyViewed(f.t, token) {
		require.True(f.t, f.ids[ad.ID], "очистка истории отменена: появился просмотр %s вне текущего теста", ad.ID)
	}
	board.ClearRecentlyViewed(f.t, token)
	require.Empty(f.t, board.GetRecentlyViewed(f.t, token), "после очистки тестовых просмотров история должна быть пустой")
}

// CreateAdvertisement создаёт своё или чужое объявление и сразу регистрирует очистку по ID
func (f *RecentHistory) CreateAdvertisement(own bool) board.Advertisement {
	f.t.Helper()
	owner := f.Owner
	if own {
		owner = f.Viewer
	}
	ad := board.CreateWithoutCleanup(f.t, owner.Token, Fields(), PhotoPath())
	f.ids[ad.ID] = true
	f.t.Cleanup(func() { board.CleanupOwnedAdvertisement(f.t, owner.Token, owner.User.Id, ad.ID) })
	f.t.Logf("Тестовое объявление: id=%s owner=%s", ad.ID, owner.User.Id)
	return ad
}
