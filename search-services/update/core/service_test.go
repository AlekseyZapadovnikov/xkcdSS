package core_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"yadro.com/course/update/core"
	"yadro.com/course/update/mocks"
)

func dummyLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func waitForPublishedIDs(t *testing.T, published <-chan []int) []int {
	t.Helper()

	select {
	case ids := <-published:
		return ids
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for update notification")
		return nil
	}
}

func TestNewService(t *testing.T) {
	t.Parallel()
	log := dummyLogger()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	words := mocks.NewMockWords(t)
	notifier := mocks.NewMockNotifier(t)

	tests := []struct {
		name        string
		concurrency int
		expectErr   bool
	}{
		{
			name:        "Valid concurrency",
			concurrency: 5,
			expectErr:   false,
		},
		{
			name:        "Invalid concurrency (zero)",
			concurrency: 0,
			expectErr:   true,
		},
		{
			name:        "Invalid concurrency (negative)",
			concurrency: -1,
			expectErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc, err := core.NewService(log, db, xkcd, words, notifier, tt.concurrency)

			if tt.expectErr {
				assert.Error(t, err)
				assert.Nil(t, svc)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, svc)
			}
		})
	}
}

func TestService_Drop(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		setupMocks func(db *mocks.MockDB, notifier *mocks.MockNotifier)
		expectErr  bool
	}{
		{
			name: "Success drop",
			setupMocks: func(db *mocks.MockDB, notifier *mocks.MockNotifier) {
				db.EXPECT().Drop(mock.Anything).Return(nil)
				notifier.EXPECT().Publish(mock.Anything, "drop", mock.Anything).Return(nil)
			},
			expectErr: false,
		},
		{
			name: "DB Drop error",
			setupMocks: func(db *mocks.MockDB, notifier *mocks.MockNotifier) {
				db.EXPECT().Drop(mock.Anything).Return(errors.New("db error"))
			},
			expectErr: true,
		},
		{
			name: "Notifier error doesn't fail Drop",
			setupMocks: func(db *mocks.MockDB, notifier *mocks.MockNotifier) {
				db.EXPECT().Drop(mock.Anything).Return(nil)
				// Ошибка в Publish логируется, но не прерывает работу Drop
				notifier.EXPECT().Publish(mock.Anything, "drop", mock.Anything).Return(errors.New("notify error"))
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			db := mocks.NewMockDB(t)
			notifier := mocks.NewMockNotifier(t)
			tt.setupMocks(db, notifier)

			svc, err := core.NewService(dummyLogger(), db, nil, nil, notifier, 1)
			require.NoError(t, err)

			err = svc.Drop(context.Background())

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestService_Drop_DBErrorResetsStatus(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, nil, nil, notifier, 1)
	require.NoError(t, err)

	ctx := context.Background()
	db.EXPECT().Drop(ctx).Return(errors.New("db error"))

	err = svc.Drop(ctx)
	require.Error(t, err)

	status, err := svc.Status(ctx)
	require.NoError(t, err)
	assert.Equal(t, core.StatusIdle, status)
}

func TestService_Status(t *testing.T) {
	t.Parallel()
	log := dummyLogger()
	db := mocks.NewMockDB(t)
	svc, err := core.NewService(log, db, nil, nil, mocks.NewMockNotifier(t), 1)
	require.NoError(t, err)
	ctx := context.Background()

	status1, err1 := svc.Status(ctx)

	assert.NoError(t, err1)
	assert.Equal(t, core.StatusIdle, status1)

	db.EXPECT().Drop(mock.Anything).RunAndReturn(func(ctx context.Context) error {
		status2, err2 := svc.Status(ctx)

		assert.NoError(t, err2)
		assert.Equal(t, core.StatusRunning, status2)
		return nil
	})
	notifierMock := mocks.NewMockNotifier(t)
	notifierMock.EXPECT().Publish(mock.Anything, "drop", mock.Anything).Return(nil)
	svc, _ = core.NewService(log, db, nil, nil, notifierMock, 1)

	_ = svc.Drop(ctx)
}

func TestService_Stats(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		setupMocks    func(xkcd *mocks.MockXKCD, db *mocks.MockDB)
		expectedStats core.ServiceStats
		expectErr     bool
	}{
		{
			name: "Success path (LastID < 404)",
			setupMocks: func(xkcd *mocks.MockXKCD, db *mocks.MockDB) {
				xkcd.EXPECT().LastID(mock.Anything).Return(100, nil)
				db.EXPECT().Stats(mock.Anything).Return(core.DBStats{}, nil)
			},
			expectedStats: core.ServiceStats{ComicsTotal: 100},
			expectErr:     false,
		},
		{
			name: "Success path (LastID >= 404)",
			setupMocks: func(xkcd *mocks.MockXKCD, db *mocks.MockDB) {
				xkcd.EXPECT().LastID(mock.Anything).Return(500, nil)
				db.EXPECT().Stats(mock.Anything).Return(core.DBStats{}, nil)
			},
			// ComicsTotal должен быть 499 (-1 за пропущенный ID 404)
			expectedStats: core.ServiceStats{ComicsTotal: 499},
			expectErr:     false,
		},
		{
			name: "XKCD error",
			setupMocks: func(xkcd *mocks.MockXKCD, db *mocks.MockDB) {
				xkcd.EXPECT().LastID(mock.Anything).Return(0, errors.New("xkcd error"))
			},
			expectErr: true,
		},
		{
			name: "DB error",
			setupMocks: func(xkcd *mocks.MockXKCD, db *mocks.MockDB) {
				xkcd.EXPECT().LastID(mock.Anything).Return(100, nil)
				db.EXPECT().Stats(mock.Anything).Return(core.DBStats{}, errors.New("db error"))
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			db := mocks.NewMockDB(t)
			xkcd := mocks.NewMockXKCD(t)
			tt.setupMocks(xkcd, db)

			svc, err := core.NewService(dummyLogger(), db, xkcd, nil, nil, 1)
			require.NoError(t, err)

			stats, err := svc.Stats(context.Background())

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedStats.ComicsTotal, stats.ComicsTotal)
			}
		})
	}
}

func TestService_Update(t *testing.T) {
	t.Parallel()
	log := dummyLogger()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	words := mocks.NewMockWords(t)
	notifier := mocks.NewMockNotifier(t)

	// Используем concurrency = 2 для проверки параллельной обработки
	svc, err := core.NewService(log, db, xkcd, words, notifier, 2)
	require.NoError(t, err)

	ctx := context.Background()

	// Сценарий: Всего вышло 405 комиксов.
	// Комиксы с 1 по 403 уже есть в БД.
	// Комикс 404 должен быть пропущен.
	// Комикс 405 должен быть скачан, обработан и сохранен в БД.

	xkcd.EXPECT().LastID(ctx).Return(405, nil)

	var existingIDs []int
	for i := 1; i <= 403; i++ {
		existingIDs = append(existingIDs, i)
	}
	db.EXPECT().IDs(ctx).Return(existingIDs, nil)

	// Настраиваем моки на обработку только 405-го комикса
	xkcdInfo := core.XKCDInfo{
		Title:         "Comic 405",
		Description:   "Desc",
		Transcription: "Trans",
		URL:           "http://405",
	}
	xkcd.EXPECT().Get(ctx, 405).Return(xkcdInfo, nil)
	words.EXPECT().Norm(ctx, mock.AnythingOfType("string")).Return([]string{"comic", "405"}, nil)
	db.EXPECT().Add(ctx, mock.MatchedBy(func(c core.Comics) bool { return c.ID == 405 })).Return(nil)

	// Ждем публикации результатов в конце работы Update
	var wg sync.WaitGroup
	wg.Add(1)
	notifier.EXPECT().Publish(mock.Anything, "update", []int{405}).RunAndReturn(func(ctx context.Context, signal string, ids []int) error {
		wg.Done()
		return nil
	})

	err = svc.Update(ctx)

	assert.NoError(t, err)

	// Ждем, чтобы асинхронная горутина (updateIndex) успела вызвать notifier.Publish
	wg.Wait()
}

func TestService_ConcurrentAccessLock(t *testing.T) {
	t.Parallel()
	log := dummyLogger()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	svc, err := core.NewService(log, db, xkcd, nil, nil, 1)
	require.NoError(t, err)

	ctx := context.Background()

	started := make(chan struct{})
	release := make(chan struct{})

	// Заставляем xkcd.LastID зависнуть, имитируя долгий процесс Update
	xkcd.EXPECT().LastID(ctx).RunAndReturn(func(ctx context.Context) (int, error) {
		close(started) // Сигнализируем, что мы внутри Update и лок захвачен
		<-release      // Ждем команды от теста для продолжения
		return 0, errors.New("aborted")
	})

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		_ = svc.Update(ctx)
	}()

	<-started // Ждем, пока фоновая горутина захватит мьютекс

	errUpdate := svc.Update(ctx)
	errDrop := svc.Drop(ctx)

	// Разблокируем фоновую горутину
	close(release)
	wg.Wait()

	// Так как в коде используется `s.lock.TryLock()`, мы ожидаем ошибку ErrAlreadyRunning
	assert.ErrorIs(t, errUpdate, core.ErrAlreadyRunning)
	assert.ErrorIs(t, errDrop, core.ErrAlreadyRunning)
}

func TestService_Update_XKCDError(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, xkcd, nil, notifier, 1)
	require.NoError(t, err)

	ctx := context.Background()
	xkcd.EXPECT().LastID(ctx).Return(0, errors.New("xkcd unavailable"))

	err = svc.Update(ctx)
	assert.Error(t, err)
}

func TestService_Update_DBIDsError(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, xkcd, nil, notifier, 1)
	require.NoError(t, err)

	ctx := context.Background()
	xkcd.EXPECT().LastID(ctx).Return(10, nil)
	db.EXPECT().IDs(ctx).Return(nil, errors.New("db ids error"))

	err = svc.Update(ctx)
	assert.Error(t, err)
}

func TestService_Update_NoNewComics(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, xkcd, nil, notifier, 1)
	require.NoError(t, err)

	ctx := context.Background()
	xkcd.EXPECT().LastID(ctx).Return(3, nil)
	db.EXPECT().IDs(ctx).Return([]int{1, 2, 3}, nil)

	published := make(chan []int, 1)
	notifier.EXPECT().Publish(mock.Anything, "update", mock.Anything).RunAndReturn(func(ctx context.Context, signal string, ids []int) error {
		published <- ids
		return nil
	})

	err = svc.Update(ctx)
	require.NoError(t, err)
	assert.Empty(t, waitForPublishedIDs(t, published))
}

func TestService_Update_PublishesAllNewIDs(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	words := mocks.NewMockWords(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, xkcd, words, notifier, 3)
	require.NoError(t, err)

	ctx := context.Background()
	xkcd.EXPECT().LastID(ctx).Return(5, nil)
	db.EXPECT().IDs(ctx).Return([]int{2, 4}, nil)

	for _, id := range []int{1, 3, 5} {
		xkcd.EXPECT().Get(ctx, id).Return(core.XKCDInfo{
			Title: fmt.Sprintf("Comic %d", id),
			URL:   fmt.Sprintf("http://%d", id),
		}, nil)
		words.EXPECT().Norm(ctx, fmt.Sprintf("Comic %d  ", id)).Return([]string{fmt.Sprintf("comic-%d", id)}, nil)
		db.EXPECT().Add(ctx, mock.MatchedBy(func(c core.Comics) bool {
			return c.ID == id && c.URL == fmt.Sprintf("http://%d", id)
		})).Return(nil)
	}

	published := make(chan []int, 1)
	notifier.EXPECT().Publish(mock.Anything, "update", mock.Anything).RunAndReturn(func(ctx context.Context, signal string, ids []int) error {
		published <- ids
		return nil
	})

	err = svc.Update(ctx)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int{1, 3, 5}, waitForPublishedIDs(t, published))
}

func TestService_Update_XKCDGetError(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, xkcd, nil, notifier, 1)
	require.NoError(t, err)

	ctx := context.Background()
	xkcd.EXPECT().LastID(ctx).Return(1, nil)
	db.EXPECT().IDs(ctx).Return([]int{}, nil)
	xkcd.EXPECT().Get(ctx, 1).Return(core.XKCDInfo{}, errors.New("fetch error"))

	var wg sync.WaitGroup
	wg.Add(1)
	notifier.EXPECT().Publish(mock.Anything, "update", mock.Anything).RunAndReturn(func(ctx context.Context, signal string, ids []int) error {
		wg.Done()
		return nil
	})

	err = svc.Update(ctx)
	assert.NoError(t, err)
	wg.Wait()
}

func TestService_Update_WordsNormError(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	words := mocks.NewMockWords(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, xkcd, words, notifier, 1)
	require.NoError(t, err)

	ctx := context.Background()
	xkcd.EXPECT().LastID(ctx).Return(1, nil)
	db.EXPECT().IDs(ctx).Return([]int{}, nil)
	xkcd.EXPECT().Get(ctx, 1).Return(core.XKCDInfo{
		Title: "Title", Description: "Desc", Transcription: "Trans", URL: "http://1",
	}, nil)
	words.EXPECT().Norm(ctx, mock.AnythingOfType("string")).Return(nil, errors.New("norm error"))

	var wg sync.WaitGroup
	wg.Add(1)
	notifier.EXPECT().Publish(mock.Anything, "update", mock.Anything).RunAndReturn(func(ctx context.Context, signal string, ids []int) error {
		wg.Done()
		return nil
	})

	err = svc.Update(ctx)
	assert.NoError(t, err)
	wg.Wait()
}

func TestService_Update_DBAddError(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	words := mocks.NewMockWords(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, xkcd, words, notifier, 1)
	require.NoError(t, err)

	ctx := context.Background()
	xkcd.EXPECT().LastID(ctx).Return(1, nil)
	db.EXPECT().IDs(ctx).Return([]int{}, nil)
	xkcd.EXPECT().Get(ctx, 1).Return(core.XKCDInfo{
		Title: "Title", Description: "Desc", Transcription: "Trans", URL: "http://1",
	}, nil)
	words.EXPECT().Norm(ctx, mock.AnythingOfType("string")).Return([]string{"word"}, nil)
	db.EXPECT().Add(ctx, mock.MatchedBy(func(c core.Comics) bool { return c.ID == 1 })).Return(errors.New("db add error"))

	var wg sync.WaitGroup
	wg.Add(1)
	notifier.EXPECT().Publish(mock.Anything, "update", mock.Anything).RunAndReturn(func(ctx context.Context, signal string, ids []int) error {
		wg.Done()
		return nil
	})

	err = svc.Update(ctx)
	assert.NoError(t, err)
	wg.Wait()
}

func TestService_Update_DBAddAlreadyExists(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	words := mocks.NewMockWords(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, xkcd, words, notifier, 1)
	require.NoError(t, err)

	ctx := context.Background()
	xkcd.EXPECT().LastID(ctx).Return(1, nil)
	db.EXPECT().IDs(ctx).Return([]int{}, nil)
	xkcd.EXPECT().Get(ctx, 1).Return(core.XKCDInfo{
		Title: "Title", Description: "Desc", Transcription: "Trans", URL: "http://1",
	}, nil)
	words.EXPECT().Norm(ctx, mock.AnythingOfType("string")).Return([]string{"word"}, nil)
	db.EXPECT().Add(ctx, mock.MatchedBy(func(c core.Comics) bool { return c.ID == 1 })).Return(core.ErrAlreadyExists)

	var wg sync.WaitGroup
	wg.Add(1)
	notifier.EXPECT().Publish(mock.Anything, "update", mock.Anything).RunAndReturn(func(ctx context.Context, signal string, ids []int) error {
		wg.Done()
		return nil
	})

	err = svc.Update(ctx)
	assert.NoError(t, err)
	wg.Wait()
}

func TestService_Update_PublishesOnlySuccessfullySavedIDs(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	words := mocks.NewMockWords(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, xkcd, words, notifier, 1)
	require.NoError(t, err)

	ctx := context.Background()
	xkcd.EXPECT().LastID(ctx).Return(2, nil)
	db.EXPECT().IDs(ctx).Return([]int{}, nil)

	xkcd.EXPECT().Get(ctx, 1).Return(core.XKCDInfo{
		Title: "First", URL: "http://1",
	}, nil)
	words.EXPECT().Norm(ctx, "First  ").Return([]string{"first"}, nil)
	db.EXPECT().Add(ctx, mock.MatchedBy(func(c core.Comics) bool { return c.ID == 1 })).Return(errors.New("db add error"))

	xkcd.EXPECT().Get(ctx, 2).Return(core.XKCDInfo{
		Title: "Second", URL: "http://2",
	}, nil)
	words.EXPECT().Norm(ctx, "Second  ").Return([]string{"second"}, nil)
	db.EXPECT().Add(ctx, mock.MatchedBy(func(c core.Comics) bool { return c.ID == 2 })).Return(nil)

	published := make(chan []int, 1)
	notifier.EXPECT().Publish(mock.Anything, "update", mock.Anything).RunAndReturn(func(ctx context.Context, signal string, ids []int) error {
		published <- ids
		return nil
	})

	err = svc.Update(ctx)
	require.NoError(t, err)

	assert.Equal(t, []int{2}, waitForPublishedIDs(t, published))
}

func TestService_Update_TruncatesPhraseBeforeNormalization(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	words := mocks.NewMockWords(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, xkcd, words, notifier, 1)
	require.NoError(t, err)

	ctx := context.Background()
	longTitle := strings.Repeat("a", 4100)

	xkcd.EXPECT().LastID(ctx).Return(1, nil)
	db.EXPECT().IDs(ctx).Return([]int{}, nil)
	xkcd.EXPECT().Get(ctx, 1).Return(core.XKCDInfo{
		Title:         longTitle,
		Description:   "description",
		Transcription: "transcription",
		URL:           "http://1",
	}, nil)
	words.EXPECT().Norm(ctx, mock.MatchedBy(func(phrase string) bool {
		return len(phrase) == 4096 && phrase == strings.Repeat("a", 4096)
	})).Return([]string{"word"}, nil)
	db.EXPECT().Add(ctx, mock.MatchedBy(func(c core.Comics) bool {
		return c.ID == 1 && c.URL == "http://1" && len(c.Words) == 1 && c.Words[0] == "word"
	})).Return(nil)

	published := make(chan []int, 1)
	notifier.EXPECT().Publish(mock.Anything, "update", mock.Anything).RunAndReturn(func(ctx context.Context, signal string, ids []int) error {
		published <- ids
		return nil
	})

	err = svc.Update(ctx)
	require.NoError(t, err)

	assert.Equal(t, []int{1}, waitForPublishedIDs(t, published))
}

func TestService_Update_NotifierErrorDoesNotFailUpdate(t *testing.T) {
	t.Parallel()
	db := mocks.NewMockDB(t)
	xkcd := mocks.NewMockXKCD(t)
	words := mocks.NewMockWords(t)
	notifier := mocks.NewMockNotifier(t)

	svc, err := core.NewService(dummyLogger(), db, xkcd, words, notifier, 1)
	require.NoError(t, err)

	ctx := context.Background()
	xkcd.EXPECT().LastID(ctx).Return(1, nil)
	db.EXPECT().IDs(ctx).Return([]int{}, nil)
	xkcd.EXPECT().Get(ctx, 1).Return(core.XKCDInfo{
		Title: "Title", URL: "http://1",
	}, nil)
	words.EXPECT().Norm(ctx, "Title  ").Return([]string{"title"}, nil)
	db.EXPECT().Add(ctx, mock.MatchedBy(func(c core.Comics) bool { return c.ID == 1 })).Return(nil)

	published := make(chan []int, 1)
	notifier.EXPECT().Publish(mock.Anything, "update", []int{1}).RunAndReturn(func(ctx context.Context, signal string, ids []int) error {
		published <- ids
		return errors.New("notify error")
	})

	err = svc.Update(ctx)
	require.NoError(t, err)

	assert.Equal(t, []int{1}, waitForPublishedIDs(t, published))
}
