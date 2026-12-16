package facade_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/OutOfStack/game-library/internal/facade"
	"github.com/OutOfStack/game-library/internal/model"
	"github.com/OutOfStack/game-library/internal/pkg/apperr"
	"github.com/OutOfStack/game-library/internal/pkg/td"
	"github.com/OutOfStack/game-library/pkg/types"
	goredis "github.com/redis/go-redis/v9"
	mock "go.uber.org/mock/gomock"
)

func (s *TestSuite) TestGetGames_Success() {
	games := []model.Game{{
		ID:            td.Int32(),
		Name:          td.String(),
		DevelopersIDs: []int32{td.Int32(), td.Int32()},
		PublishersIDs: []int32{td.Int32(), td.Int32()},
		ReleaseDate:   types.DateOf(td.Date()),
		GenresIDs:     []int32{td.Int32(), td.Int32()},
		LogoURL:       td.String(),
		Rating:        td.Float64n(5),
		Summary:       td.String(),
		Slug:          td.String(),
		PlatformsIDs:  []int32{td.Int32(), td.Int32()},
		Screenshots:   []string{td.String(), td.String()},
		Websites:      []string{td.String(), td.String()},
		IGDBRating:    td.Float64n(100),
		IGDBID:        td.Int64(),
	}}
	var count = td.Uint64()

	s.storageMock.EXPECT().GetGames(s.ctx, mock.Any(), mock.Any(), mock.Any()).Return(games, nil)
	s.storageMock.EXPECT().GetGamesCount(s.ctx, mock.Any()).Return(count, nil)
	s.redisClientMock.EXPECT().GetStruct(s.ctx, mock.Any(), mock.Any()).Return(goredis.Nil).Times(2)
	s.redisClientMock.EXPECT().SetStruct(s.ctx, mock.Any(), games, time.Duration(0)).Return(nil)
	s.redisClientMock.EXPECT().SetStruct(s.ctx, mock.Any(), count, time.Duration(0)).Return(nil)

	res, cnt, err := s.provider.GetGames(s.ctx, 1, 10, model.GamesFilter{})

	s.Require().NoError(err)
	s.Len(res, 1)
	s.Equal(games[0], res[0])
	s.Equal(count, cnt)
}

func (s *TestSuite) TestGetGames_Error() {
	s.storageMock.EXPECT().GetGames(s.ctx, mock.Any(), mock.Any(), mock.Any()).Return(nil, errors.New("new error"))
	s.storageMock.EXPECT().GetGamesCount(s.ctx, mock.Any()).Return(uint64(0), errors.New("count error"))
	s.redisClientMock.EXPECT().GetStruct(s.ctx, mock.Any(), mock.Any()).Return(goredis.Nil).Times(2)

	res, cnt, err := s.provider.GetGames(s.ctx, 1, 10, model.GamesFilter{})

	s.Require().Error(err)
	s.Empty(res)
	s.Equal(uint64(0), cnt)
}

func (s *TestSuite) TestGetGameByID_Success() {
	game := model.Game{
		ID:            td.Int32(),
		Name:          td.String(),
		DevelopersIDs: []int32{td.Int32(), td.Int32()},
		PublishersIDs: []int32{td.Int32(), td.Int32()},
		ReleaseDate:   types.DateOf(td.Date()),
		GenresIDs:     []int32{td.Int32(), td.Int32()},
		LogoURL:       td.String(),
		Rating:        td.Float64n(5),
		Summary:       td.String(),
		Slug:          td.String(),
		PlatformsIDs:  []int32{td.Int32(), td.Int32()},
		Screenshots:   []string{td.String(), td.String()},
		Websites:      []string{td.String(), td.String()},
		IGDBRating:    td.Float64n(100),
		IGDBID:        td.Int64(),
	}

	s.storageMock.EXPECT().GetGameByID(s.ctx, game.ID).Return(game, nil)
	s.redisClientMock.EXPECT().GetStruct(s.ctx, mock.Any(), mock.Any()).Return(goredis.Nil)
	s.redisClientMock.EXPECT().SetStruct(s.ctx, mock.Any(), game, time.Duration(0)).Return(nil)

	res, err := s.provider.GetGameByID(s.ctx, game.ID)

	s.Require().NoError(err)
	s.Equal(game, res)
}

func (s *TestSuite) TestGetGameByID_Error() {
	s.storageMock.EXPECT().GetGameByID(s.ctx, mock.Any()).Return(model.Game{}, errors.New("not found"))
	s.redisClientMock.EXPECT().GetStruct(s.ctx, mock.Any(), mock.Any()).Return(goredis.Nil)

	res, err := s.provider.GetGameByID(s.ctx, td.Int32())

	s.Require().Error(err)
	s.Equal(model.Game{}, res)
}

func (s *TestSuite) TestGetGameDetailsByID_HydratesRelatedGamesInStoredOrder() {
	game := model.Game{
		ID:               td.Int32(),
		SimilarGameIDs:   []int32{2, 99, 1},
		FranchiseGameIDs: []int32{3, 2},
	}
	summaries := []model.GameSummary{{ID: 2}, {ID: 1}, {ID: 3}, {ID: 2}}
	s.storageMock.EXPECT().GetGameByID(s.ctx, game.ID).Return(game, nil)
	s.storageMock.EXPECT().GetGameSummariesByIDs(s.ctx, []int32{2, 99, 1, 3, 2}).Return(summaries, nil)
	s.redisClientMock.EXPECT().GetStruct(s.ctx, mock.Any(), mock.Any()).Return(goredis.Nil)
	s.redisClientMock.EXPECT().SetStruct(s.ctx, mock.Any(), game, time.Duration(0)).Return(nil)

	details, err := s.provider.GetGameDetailsByID(s.ctx, game.ID)

	s.Require().NoError(err)
	s.Equal([]int32{2, 1}, []int32{details.SimilarGames[0].ID, details.SimilarGames[1].ID})
	s.Equal([]int32{3, 2}, []int32{details.FranchiseGames[0].ID, details.FranchiseGames[1].ID})
}

func (s *TestSuite) TestUpdateGameIGDBInfo_InvalidatesGameCache() {
	gameID := td.Int32()
	data := model.UpdateGameIGDBData{Name: td.String()}
	s.storageMock.EXPECT().UpdateGameIGDBInfo(s.ctx, gameID, data).Return(nil)
	s.redisClientMock.EXPECT().Delete(s.ctx, fmt.Sprintf("game|%d", gameID)).Return(nil)

	err := s.provider.UpdateGameIGDBInfo(s.ctx, gameID, data)

	s.Require().NoError(err)
}

func (s *TestSuite) TestUpdateGameIGDBInfo_CacheDeleteError_ShouldNotFail() {
	gameID := td.Int32()
	data := model.UpdateGameIGDBData{Name: td.String()}
	s.storageMock.EXPECT().UpdateGameIGDBInfo(s.ctx, gameID, data).Return(nil)
	s.redisClientMock.EXPECT().Delete(s.ctx, fmt.Sprintf("game|%d", gameID)).Return(errors.New("cache error"))

	err := s.provider.UpdateGameIGDBInfo(s.ctx, gameID, data)

	s.Require().NoError(err)
}

func (s *TestSuite) TestUpdateGameIGDBInfo_UpdateErrorDoesNotInvalidateCache() {
	gameID := td.Int32()
	data := model.UpdateGameIGDBData{Name: td.String()}
	s.storageMock.EXPECT().UpdateGameIGDBInfo(s.ctx, gameID, data).Return(errors.New("update error"))

	err := s.provider.UpdateGameIGDBInfo(s.ctx, gameID, data)

	s.Require().Error(err)
}

func (s *TestSuite) TestCreateGame_Success() {
	gameID := td.Int31()
	developerID, publisherID := td.Int31(), td.Int31()
	createGame := model.CreateGame{
		Name:         td.String(),
		Developer:    td.String(),
		Publisher:    td.String(),
		ReleaseDate:  td.Date().String(),
		GenresIDs:    []int32{td.Int32(), td.Int32()},
		LogoURL:      td.String(),
		Summary:      td.String(),
		Slug:         td.String(),
		PlatformsIDs: []int32{td.Int32(), td.Int32()},
		Screenshots:  []string{td.String(), td.String()},
		Websites:     []string{td.String(), td.String()},
	}

	createGameData := model.CreateGameData{
		Name:             createGame.Name,
		DevelopersIDs:    []int32{developerID},
		PublishersIDs:    []int32{publisherID},
		ReleaseDate:      createGame.ReleaseDate,
		GenresIDs:        createGame.GenresIDs,
		LogoURL:          createGame.LogoURL,
		Summary:          createGame.Summary,
		Slug:             createGame.Slug,
		PlatformsIDs:     createGame.PlatformsIDs,
		Screenshots:      createGame.Screenshots,
		Websites:         createGame.Websites,
		ModerationStatus: model.ModerationStatusPending,
	}

	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0).Add(-time.Millisecond)

	s.storageMock.EXPECT().RunWithTx(mock.Any(), mock.Any()).
		DoAndReturn(func(ctx context.Context, txFunc func(ctx context.Context) error) error {
			return txFunc(ctx)
		}).Times(2)
	s.storageMock.EXPECT().GetCompanyIDByName(s.ctx, createGame.Developer).Return(int32(0), nil)
	s.storageMock.EXPECT().CreateCompany(s.ctx, model.Company{Name: createGame.Developer}).Return(developerID, nil)
	s.storageMock.EXPECT().GetCompanyIDByName(s.ctx, createGame.Publisher).Return(publisherID, nil)
	s.storageMock.EXPECT().GetPublisherGamesCount(s.ctx, publisherID, startOfMonth, endOfMonth).Return(1, nil)
	s.storageMock.EXPECT().CreateGame(s.ctx, createGameData).Return(gameID, nil)
	s.storageMock.EXPECT().GetGameByID(s.ctx, gameID).Return(model.Game{PublishersIDs: []int32{publisherID}}, nil)
	moderationID := td.Int32()
	s.storageMock.EXPECT().CreateModerationRecord(s.ctx, mock.Any()).Return(moderationID, nil)
	s.storageMock.EXPECT().UpdateGameModerationID(s.ctx, gameID, moderationID).Return(nil)
	s.storageMock.EXPECT().GetGameTrendingData(mock.Any(), gameID).Return(model.GameTrendingData{}, nil).AnyTimes()
	s.storageMock.EXPECT().UpdateGameTrendingIndex(mock.Any(), gameID, mock.Any()).Return(nil).AnyTimes()

	s.redisClientMock.EXPECT().DeleteByMatch(mock.Any(), mock.Any()).Return(nil).AnyTimes()
	s.redisClientMock.EXPECT().GetStruct(mock.Any(), mock.Any(), mock.Any()).Return(nil).AnyTimes()
	s.redisClientMock.EXPECT().Delete(mock.Any(), mock.Any()).Return(nil).AnyTimes()

	id, err := s.provider.CreateGame(s.ctx, createGame)

	s.Require().NoError(err)
	s.Equal(gameID, id)
}

func (s *TestSuite) TestCreateGame_Error() {
	developerID, publisherID := td.Int32(), td.Int32()
	createGame := model.CreateGame{
		Developer: td.String(),
		Publisher: td.String(),
	}

	createGameData := model.CreateGameData{
		DevelopersIDs:    []int32{developerID},
		PublishersIDs:    []int32{publisherID},
		ModerationStatus: model.ModerationStatusPending,
	}

	s.storageMock.EXPECT().RunWithTx(mock.Any(), mock.Any()).
		DoAndReturn(func(ctx context.Context, txFunc func(ctx context.Context) error) error {
			return txFunc(ctx)
		})
	s.storageMock.EXPECT().GetCompanyIDByName(s.ctx, createGame.Developer).Return(developerID, nil)
	s.storageMock.EXPECT().GetCompanyIDByName(s.ctx, createGame.Publisher).Return(publisherID, nil)
	s.storageMock.EXPECT().GetPublisherGamesCount(s.ctx, publisherID, mock.Any(), mock.Any()).Return(1, nil)
	s.storageMock.EXPECT().CreateGame(s.ctx, createGameData).Return(int32(0), errors.New("new error"))

	id, err := s.provider.CreateGame(s.ctx, createGame)

	s.Require().Error(err)
	s.Equal(int32(0), id)
}

func (s *TestSuite) TestCreateGame_MonthlyLimitReached() {
	developerID, publisherID := td.Int32(), td.Int32()
	createGame := model.CreateGame{
		Developer: td.String(),
		Publisher: td.String(),
	}

	s.storageMock.EXPECT().RunWithTx(mock.Any(), mock.Any()).
		DoAndReturn(func(ctx context.Context, txFunc func(ctx context.Context) error) error {
			return txFunc(ctx)
		})
	s.storageMock.EXPECT().GetCompanyIDByName(s.ctx, createGame.Developer).Return(developerID, nil)
	s.storageMock.EXPECT().GetCompanyIDByName(s.ctx, createGame.Publisher).Return(publisherID, nil)
	s.storageMock.EXPECT().GetPublisherGamesCount(s.ctx, publisherID, mock.Any(), mock.Any()).Return(facade.MaxGamesPerPublisherPerMonth, nil)

	id, err := s.provider.CreateGame(s.ctx, createGame)

	s.Require().Error(err)
	s.Contains(err.Error(), fmt.Sprintf("publishing monthly limit of %d reached", facade.MaxGamesPerPublisherPerMonth))
	s.Equal(int32(0), id)
}

func (s *TestSuite) TestUpdateGame_Success() {
	game := model.Game{
		ID:            td.Int32(),
		PublishersIDs: []int32{td.Int32()},
	}
	updateGame := model.UpdateGame{
		Publisher: td.String(),
	}
	updateGameData := model.UpdateGameData{
		PublishersIDs:    game.PublishersIDs,
		ModerationStatus: model.ModerationStatusPending,
	}

	s.storageMock.EXPECT().RunWithTx(mock.Any(), mock.Any()).
		DoAndReturn(func(ctx context.Context, txFunc func(ctx context.Context) error) error {
			return txFunc(ctx)
		}).Times(2)
	s.storageMock.EXPECT().GetGameByID(s.ctx, game.ID).Return(game, nil).AnyTimes()
	s.storageMock.EXPECT().GetCompanyIDByName(s.ctx, updateGame.Publisher).Return(game.PublishersIDs[0], nil)
	s.storageMock.EXPECT().UpdateGame(s.ctx, game.ID, updateGameData).Return(nil)
	moderationID := td.Int32()
	s.storageMock.EXPECT().CreateModerationRecord(s.ctx, mock.Any()).Return(moderationID, nil)
	s.storageMock.EXPECT().UpdateGameModerationID(s.ctx, game.ID, moderationID).Return(nil)
	s.storageMock.EXPECT().GetGameTrendingData(mock.Any(), game.ID).Return(model.GameTrendingData{}, nil).AnyTimes()
	s.storageMock.EXPECT().UpdateGameTrendingIndex(mock.Any(), game.ID, mock.Any()).Return(nil).AnyTimes()

	s.redisClientMock.EXPECT().DeleteByMatch(mock.Any(), mock.Any()).Return(nil).AnyTimes()
	s.redisClientMock.EXPECT().GetStruct(mock.Any(), mock.Any(), mock.Any()).Return(nil).AnyTimes()
	s.redisClientMock.EXPECT().Delete(mock.Any(), mock.Any()).Return(nil).AnyTimes()

	err := s.provider.UpdateGame(s.ctx, game.ID, updateGame)

	s.Require().NoError(err)
}

func (s *TestSuite) TestUpdateGame_Forbidden() {
	game := model.Game{
		ID: td.Int32(),
	}
	updateGame := model.UpdateGame{
		Publisher: td.String(),
	}

	s.storageMock.EXPECT().RunWithTx(mock.Any(), mock.Any()).
		DoAndReturn(func(ctx context.Context, txFunc func(ctx context.Context) error) error {
			return txFunc(ctx)
		})
	s.storageMock.EXPECT().GetGameByID(s.ctx, game.ID).Return(game, nil)
	s.storageMock.EXPECT().GetCompanyIDByName(s.ctx, updateGame.Publisher).Return(td.Int32(), nil)

	err := s.provider.UpdateGame(s.ctx, game.ID, updateGame)

	s.Require().Error(err)
	s.True(apperr.IsStatusCode(err, http.StatusForbidden))
}

func (s *TestSuite) TestUpdateGame_Error() {
	gameID := td.Int32()
	updateGame := model.UpdateGame{
		Publisher: td.String(),
	}

	s.storageMock.EXPECT().RunWithTx(mock.Any(), mock.Any()).
		DoAndReturn(func(ctx context.Context, txFunc func(ctx context.Context) error) error {
			return txFunc(ctx)
		})
	s.storageMock.EXPECT().GetGameByID(s.ctx, gameID).Return(model.Game{}, errors.New("new error"))

	err := s.provider.UpdateGame(s.ctx, gameID, updateGame)

	s.Require().Error(err)
}

func (s *TestSuite) TestDeleteGame_Success() {
	publisher := td.String()
	game := model.Game{
		ID:            td.Int32(),
		PublishersIDs: []int32{td.Int32()},
	}

	s.storageMock.EXPECT().GetCompanyIDByName(s.ctx, publisher).Return(game.PublishersIDs[0], nil)
	s.storageMock.EXPECT().GetGameByID(s.ctx, game.ID).Return(game, nil)
	s.storageMock.EXPECT().DeleteGame(s.ctx, game.ID).Return(nil)

	s.redisClientMock.EXPECT().DeleteByMatch(mock.Any(), mock.Any()).Return(nil).AnyTimes()
	s.redisClientMock.EXPECT().Delete(mock.Any(), mock.Any()).Return(nil).AnyTimes()

	err := s.provider.DeleteGame(s.ctx, game.ID, publisher)

	s.Require().NoError(err)
}

func (s *TestSuite) TestDeleteGame_Forbidden() {
	publisher := td.String()
	game := model.Game{
		ID: td.Int32(),
	}

	s.storageMock.EXPECT().GetCompanyIDByName(s.ctx, publisher).Return(td.Int32(), nil)
	s.storageMock.EXPECT().GetGameByID(s.ctx, game.ID).Return(game, nil)

	err := s.provider.DeleteGame(s.ctx, game.ID, publisher)

	s.Require().Error(err)
	s.True(apperr.IsStatusCode(err, http.StatusForbidden))
}

func (s *TestSuite) TestDeleteGame_Error() {
	publisher := td.String()
	game := model.Game{
		ID:            td.Int32(),
		PublishersIDs: []int32{td.Int32()},
	}

	s.storageMock.EXPECT().GetCompanyIDByName(s.ctx, publisher).Return(game.PublishersIDs[0], nil)
	s.storageMock.EXPECT().GetGameByID(s.ctx, game.ID).Return(game, nil)
	s.storageMock.EXPECT().DeleteGame(s.ctx, game.ID).Return(errors.New("new error"))

	err := s.provider.DeleteGame(s.ctx, game.ID, publisher)

	s.Require().Error(err)
}

func (s *TestSuite) TestUpdateGameTrendingIndex_Success() {
	gameID := td.Int32()
	trendingData := model.GameTrendingData{
		ReleaseDate:     time.Now().AddDate(0, 0, -td.Intn(5000)),
		IGDBRating:      td.Float64n(100),
		IGDBRatingCount: 100 + int32(td.Intn(100)),
		Rating:          td.Float64n(5),
		RatingCount:     td.Int31(),
	}

	s.storageMock.EXPECT().GetGameTrendingData(s.ctx, gameID).Return(trendingData, nil)
	s.storageMock.EXPECT().UpdateGameTrendingIndex(s.ctx, gameID, mock.Any()).Return(nil)

	err := s.provider.UpdateGameTrendingIndex(s.ctx, gameID)

	s.Require().NoError(err)
}

// trendingIndex returns trending index saved for provided data
func (s *TestSuite) trendingIndex(data model.GameTrendingData) float64 {
	var index float64
	gameID := td.Int32()
	s.storageMock.EXPECT().GetGameTrendingData(s.ctx, gameID).Return(data, nil)
	s.storageMock.EXPECT().UpdateGameTrendingIndex(s.ctx, gameID, mock.Any()).DoAndReturn(func(_ context.Context, _ int32, v float64) error {
		index = v
		return nil
	})
	s.Require().NoError(s.provider.UpdateGameTrendingIndex(s.ctx, gameID))
	return index
}

func (s *TestSuite) TestUpdateGameTrendingIndex_Formula() {
	released := time.Unix(0, 0).UTC().AddDate(0, 0, 18000) // 100 age steps
	base := model.GameTrendingData{ReleaseDate: released, IGDBRating: 70, IGDBRatingCount: 127}

	s.InDelta(100, s.trendingIndex(model.GameTrendingData{ReleaseDate: released}), 1e-9, "no votes")
	s.InDelta(107, s.trendingIndex(base), 1e-9, "average rating")

	doubledVotes := base
	doubledVotes.IGDBRatingCount = 255
	s.InDelta(108, s.trendingIndex(doubledVotes), 1e-9, "doubled votes")

	newer := base
	newer.ReleaseDate = released.AddDate(0, 0, 180)
	s.InDelta(108, s.trendingIndex(newer), 1e-9, "180 days newer")

	// (70*20 + 90*20) / 40 = 80
	rated := model.GameTrendingData{ReleaseDate: released, IGDBRating: 90, IGDBRatingCount: 20}
	s.InDelta(100+math.Log2(21)+1, s.trendingIndex(rated), 1e-9, "higher rating")

	// 4 user votes are worth 20 igdb votes, 4.5 stars are worth 90 points
	userRated := model.GameTrendingData{ReleaseDate: released, Rating: 4.5, RatingCount: 4}
	s.InDelta(s.trendingIndex(rated), s.trendingIndex(userRated), 1e-9, "user votes")
}

func (s *TestSuite) TestUpdateGameTrendingIndex_SingleUserVoteDoesNotOutweighYears() {
	old := model.GameTrendingData{ReleaseDate: time.Now().AddDate(-4, 0, 0), IGDBRating: 80, IGDBRatingCount: 50, Rating: 5, RatingCount: 1}
	recent := model.GameTrendingData{ReleaseDate: time.Now().AddDate(0, -1, 0), IGDBRating: 80, IGDBRatingCount: 50}

	s.Greater(s.trendingIndex(recent), s.trendingIndex(old))
}

func (s *TestSuite) TestUpdateGameTrendingIndex_FutureReleaseHasNoAdvantage() {
	today := model.GameTrendingData{ReleaseDate: time.Now(), IGDBRating: 80, IGDBRatingCount: 50}
	future := today
	future.ReleaseDate = time.Now().AddDate(50, 0, 0)

	s.InDelta(s.trendingIndex(today), s.trendingIndex(future), 0.001)
}

func (s *TestSuite) TestUpdateGameTrendingIndex_GetDataError() {
	gameID := td.Int32()

	s.storageMock.EXPECT().GetGameTrendingData(s.ctx, gameID).Return(model.GameTrendingData{}, errors.New("get data error"))

	err := s.provider.UpdateGameTrendingIndex(s.ctx, gameID)

	s.Require().Error(err)
	s.Contains(err.Error(), "get data error")
}

func (s *TestSuite) TestUpdateGameTrendingIndex_UpdateError() {
	gameID := td.Int32()
	trendingData := model.GameTrendingData{
		ReleaseDate:     time.Now().AddDate(0, 0, -td.Intn(5000)),
		IGDBRating:      td.Float64n(100),
		IGDBRatingCount: 100 + int32(td.Intn(100)),
		Rating:          td.Float64n(5),
		RatingCount:     td.Int31(),
	}

	s.storageMock.EXPECT().GetGameTrendingData(s.ctx, gameID).Return(trendingData, nil)
	s.storageMock.EXPECT().UpdateGameTrendingIndex(s.ctx, gameID, mock.Any()).Return(errors.New("update error"))

	err := s.provider.UpdateGameTrendingIndex(s.ctx, gameID)

	s.Require().Error(err)
	s.Contains(err.Error(), "update error")
}
