package taskprocessor_test

import (
	"context"
	"errors"
	"slices"

	"github.com/OutOfStack/game-library/internal/model"
	"github.com/OutOfStack/game-library/internal/pkg/td"
	"go.uber.org/mock/gomock"
)

func (s *TestSuite) TestStartUpdateTrendingIndex_Success() {
	task := model.Task{
		Name:     "update_trending_index",
		Status:   model.IdleTaskStatus,
		RunCount: 0,
		Settings: []byte(`{}`),
	}

	batches := [][]int32{{1, 2, 3}, {5, 8}}

	s.storageMock.EXPECT().RunWithTx(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, f func(context.Context) error) error { return f(ctx) })
	s.storageMock.EXPECT().GetTask(gomock.Any(), task.Name).Return(task, nil)
	s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(nil)

	// all batches are processed in a single run
	s.storageMock.EXPECT().GetGamesIDsAfterID(gomock.Any(), int32(0), 300).Return(batches[0], nil)
	s.storageMock.EXPECT().GetGamesIDsAfterID(gomock.Any(), int32(3), 300).Return(batches[1], nil)
	s.storageMock.EXPECT().GetGamesIDsAfterID(gomock.Any(), int32(8), 300).Return(nil, nil)
	for _, gameID := range slices.Concat(batches...) {
		s.gameFacadeMock.EXPECT().UpdateGameTrendingIndex(gomock.Any(), gameID).Return(nil)
	}

	s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(nil)

	err := s.provider.StartUpdateTrendingIndex()

	s.Require().NoError(err)
}

func (s *TestSuite) TestStartUpdateTrendingIndex_NoGames() {
	task := model.Task{
		Name:     "update_trending_index",
		Status:   model.IdleTaskStatus,
		RunCount: 0,
		Settings: []byte(`{}`),
	}

	s.storageMock.EXPECT().RunWithTx(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, f func(context.Context) error) error { return f(ctx) })
	s.storageMock.EXPECT().GetTask(gomock.Any(), task.Name).Return(task, nil)
	s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(nil)

	s.storageMock.EXPECT().GetGamesIDsAfterID(gomock.Any(), int32(0), 300).Return([]int32{}, nil)

	s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(nil)

	err := s.provider.StartUpdateTrendingIndex()

	s.Require().NoError(err)
}

func (s *TestSuite) TestStartUpdateTrendingIndex_GetGamesError() {
	task := model.Task{
		Name:     "update_trending_index",
		Status:   model.IdleTaskStatus,
		RunCount: 0,
		Settings: []byte(`{}`),
	}

	s.storageMock.EXPECT().RunWithTx(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, f func(context.Context) error) error { return f(ctx) })
	s.storageMock.EXPECT().GetTask(gomock.Any(), task.Name).Return(task, nil)
	s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(nil)

	s.storageMock.EXPECT().GetGamesIDsAfterID(gomock.Any(), int32(0), 300).Return(nil, errors.New("database error"))

	s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(nil)

	err := s.provider.StartUpdateTrendingIndex()

	s.Require().NoError(err)
}

func (s *TestSuite) TestStartUpdateTrendingIndex_UpdateGameError() {
	task := model.Task{
		Name:     "update_trending_index",
		Status:   model.IdleTaskStatus,
		RunCount: 0,
		Settings: []byte(`{}`),
	}

	gameIDs := []int32{td.Int31(), td.Int31()}

	s.storageMock.EXPECT().RunWithTx(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, f func(context.Context) error) error { return f(ctx) })
	s.storageMock.EXPECT().GetTask(gomock.Any(), task.Name).Return(task, nil)
	s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(nil)

	s.storageMock.EXPECT().GetGamesIDsAfterID(gomock.Any(), int32(0), 300).Return(gameIDs, nil)
	s.storageMock.EXPECT().GetGamesIDsAfterID(gomock.Any(), gameIDs[1], 300).Return(nil, nil)

	s.gameFacadeMock.EXPECT().UpdateGameTrendingIndex(gomock.Any(), gameIDs[0]).Return(errors.New("update error"))
	s.gameFacadeMock.EXPECT().UpdateGameTrendingIndex(gomock.Any(), gameIDs[1]).Return(nil)

	s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(nil)

	err := s.provider.StartUpdateTrendingIndex()

	s.Require().NoError(err)
}
