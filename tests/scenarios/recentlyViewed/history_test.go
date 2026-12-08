package recentlyViewed

import (
	"fmt"
	"os"
	"testing"

	"api-tests-template/internal/managers/auth"
	"api-tests-template/internal/managers/board"
	"api-tests-template/tests/fixtures"

	"github.com/stretchr/testify/require"
)

func TestRecentlyViewedRecord(t *testing.T) {
	for _, tc := range []struct {
		name string
		own  bool
	}{{"чужое объявление", false}, {"своё объявление", true}} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			f := fixtures.RecentlyViewed(t)
			ad := f.CreateAdvertisement(tc.own)

			// Act
			board.RecordView(t, f.Viewer.Token, ad.ID)

			// Assert
			items := board.GetRecentlyViewed(t, f.Viewer.Token)
			require.Len(t, items, 1, "после POST /recently-viewed: items содержит одно объявление")
			require.Equal(t, ad, items[0], "после записи просмотра: ID, владелец, поля, фото и даты должны совпадать с созданным объявлением")
			assertTimestamp(t, items[0].CreatedAt, "created_at")
			assertTimestamp(t, items[0].UpdatedAt, "updated_at")
		})
	}
}

func TestRecentlyViewedLimit(t *testing.T) {
	// Arrange
	f := fixtures.RecentlyViewed(t)
	ads := make([]board.Advertisement, 0, 6)
	for range 6 {
		ads = append(ads, f.CreateAdvertisement(false))
	}
	board.ClearRecentlyViewed(t, f.Viewer.Token)

	for _, tc := range []struct {
		name string
		from int
		to   int
	}{
		{"пустая история", 0, 0},
		{"после A", 0, 1},
		{"после B C D", 1, 4},
		{"после E", 4, 5},
		{"после F остаются B–F", 5, 6},
	} {
		if !t.Run(tc.name, func(t *testing.T) {
			// Act
			for _, ad := range ads[tc.from:tc.to] {
				board.RecordView(t, f.Viewer.Token, ad.ID)
			}

			// Assert
			assertHistoryContents(t, f.Viewer.Token, tc.name, ads[max(0, tc.to-5):tc.to])
		}) {
			return
		}
	}
}

func TestRecentlyViewedOrder(t *testing.T) {
	// Arrange
	f := fixtures.RecentlyViewed(t)
	first := f.CreateAdvertisement(false)
	second := f.CreateAdvertisement(false)
	third := f.CreateAdvertisement(false)

	// Act
	for _, id := range []string{first.ID, third.ID, second.ID} {
		board.RecordView(t, f.Viewer.Token, id)
	}

	// Assert
	assertHistory(t, f.Viewer.Token, "порядок просмотра отличается от порядка публикации", second.ID, third.ID, first.ID)
	assertHistory(t, f.Viewer.Token, "повторное чтение не меняет порядок просмотров", second.ID, third.ID, first.ID)
}

func TestRecentlyViewedRepeatedView(t *testing.T) {
	for _, tc := range []struct {
		name     string
		views    []int
		expected []int
	}{
		{"повтор последнего без дубликата", []int{0, 1, 1}, []int{1, 0}},
		{"повтор старого перемещает его наверх", []int{0, 1, 0}, []int{0, 1}},
		{"повтор после заполнения лимита", []int{0, 1, 2, 3, 4, 0}, []int{0, 4, 3, 2, 1}},
		{"возврат вытесненного объявления", []int{0, 1, 2, 3, 4, 5, 0}, []int{0, 5, 4, 3, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			f := fixtures.RecentlyViewed(t)
			count := 0
			for _, index := range tc.views {
				count = max(count, index+1)
			}
			ads := make([]board.Advertisement, 0, count)
			for range count {
				ads = append(ads, f.CreateAdvertisement(false))
			}

			// Act
			for _, index := range tc.views {
				board.RecordView(t, f.Viewer.Token, ads[index].ID)
			}

			// Assert
			expected := make([]string, 0, len(tc.expected))
			for _, index := range tc.expected {
				expected = append(expected, ads[index].ID)
			}
			assertHistory(t, f.Viewer.Token, "повтор обновляет позицию, не добавляя дубликат", expected...)
		})
	}
}

func TestRecentlyViewedClear(t *testing.T) {
	for _, count := range []int{0, 1, 5, 6} {
		t.Run(fmt.Sprintf("очистка_после_%d_просмотров", count), func(t *testing.T) {
			// Arrange
			f := fixtures.RecentlyViewed(t)
			otherHistory := f.OtherHistory()
			ads := make([]board.Advertisement, 0, count)
			for range count {
				ad := f.CreateAdvertisement(false)
				ads = append(ads, ad)
				board.RecordView(t, f.Viewer.Token, ad.ID)
			}
			require.Len(t, board.GetRecentlyViewed(t, f.Viewer.Token), min(count, 5), "перед очисткой: история подготовлена")

			// Act
			board.ClearRecentlyViewed(t, f.Viewer.Token)

			// Assert
			assertHistory(t, f.Viewer.Token, "после очистки история пуста")
			require.Equal(t, otherHistory, board.GetRecentlyViewed(t, f.Owner.Token), "очистка пользователя A не меняет историю B")
			for _, ad := range ads {
				require.Equal(t, ad, board.GetAdvertisement(t, ad.ID), "очистка просмотров не удаляет и не меняет объявление %s", ad.ID)
			}
			board.ClearRecentlyViewed(t, f.Viewer.Token)
			assertHistory(t, f.Viewer.Token, "повторная очистка оставляет историю пустой")
			ad := f.CreateAdvertisement(false)
			board.RecordView(t, f.Viewer.Token, ad.ID)
			assertHistory(t, f.Viewer.Token, "новый просмотр после очистки не восстанавливает прежние записи", ad.ID)
		})
	}
}

func TestRecentlyViewedIsolation(t *testing.T) {
	// Arrange
	f := fixtures.RecentlyViewed(t)
	otherHistory := f.OtherHistory()
	ad := f.CreateAdvertisement(false)

	// Act
	board.RecordView(t, f.Viewer.Token, ad.ID)

	// Assert
	assertHistory(t, f.Viewer.Token, "просмотр принадлежит пользователю A", ad.ID)
	require.Equal(t, otherHistory, board.GetRecentlyViewed(t, f.Owner.Token), "запись просмотра A не меняет историю B, даже если B владеет объявлением")
}

func TestRecentlyViewedPersistsAcrossLogin(t *testing.T) {
	// Arrange
	f := fixtures.RecentlyViewed(t)
	ad := f.CreateAdvertisement(false)
	board.RecordView(t, f.Viewer.Token, ad.ID)

	// Act
	session := auth.Login(t, os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))

	// Assert
	require.Equal(t, f.Viewer.User.Id, session.User.Id, "повторный вход возвращает того же пользователя")
	assertHistory(t, session.Token, "история доступна после повторной авторизации", ad.ID)
}

func TestRecentlyViewedDeletedAdvertisement(t *testing.T) {
	for _, tc := range []struct {
		name    string
		deleted int
	}{
		{"удалено последнее просмотренное", 1},
		{"удалено предыдущее просмотренное", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			f := fixtures.RecentlyViewed(t)
			ads := []board.Advertisement{f.CreateAdvertisement(false), f.CreateAdvertisement(false)}
			for _, ad := range ads {
				board.RecordView(t, f.Viewer.Token, ad.ID)
			}
			assertHistory(t, f.Viewer.Token, "до удаления видны оба объявления", ads[1].ID, ads[0].ID)

			// Act
			board.DeleteAdvertisement(t, f.Owner.Token, ads[tc.deleted].ID)

			// Assert
			assertHistory(t, f.Viewer.Token, "история содержит только доступное объявление", ads[1-tc.deleted].ID)
		})
	}
}
