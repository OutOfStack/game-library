package taskprocessor

import (
	"context"
	"fmt"

	"github.com/OutOfStack/game-library/internal/model"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.uber.org/zap"
)

const (
	// UpdateTrendingIndexTaskName task name for updating trending index
	UpdateTrendingIndexTaskName = "update_trending_index"

	updateTrendingIndexBatchSize = 300
)

var (
	updateTrendingIndexProcessedTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "update_trending_index_processed_total",
		Help: "Total number of games processed for trending index updates",
	})

	updateTrendingIndexUpdatedTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "update_trending_index_updated_total",
		Help: "Total number of games successfully updated with new trending index",
	})
)

// StartUpdateTrendingIndex starts the update trending index task.
// All games are processed in a single run to keep their indexes comparable
func (tp *TaskProvider) StartUpdateTrendingIndex() error {
	taskFn := func(ctx context.Context, settings model.TaskSettings) (model.TaskSettings, error) {
		var lastID int32
		var processedCount, updatedCount int

		for {
			gameIDs, err := tp.storage.GetGamesIDsAfterID(ctx, lastID, updateTrendingIndexBatchSize)
			if err != nil {
				return settings, fmt.Errorf("get games for trending index update: %v", err)
			}
			if len(gameIDs) == 0 {
				break
			}

			for _, gameID := range gameIDs {
				err = tp.gameFacade.UpdateGameTrendingIndex(ctx, gameID)
				if err != nil {
					tp.log.Error("failed to update trending index", zap.Int32("game_id", gameID), zap.Error(err))
					continue
				}

				updatedCount++
				updateTrendingIndexUpdatedTotal.Inc()
			}

			lastID = gameIDs[len(gameIDs)-1]
			processedCount += len(gameIDs)
			updateTrendingIndexProcessedTotal.Add(float64(len(gameIDs)))
		}

		tp.log.Info("task info",
			zap.String("name", UpdateTrendingIndexTaskName),
			zap.Int("games_processed", processedCount),
			zap.Int("games_updated", updatedCount))

		return settings, nil
	}

	return tp.DoTask(UpdateTrendingIndexTaskName, taskFn)
}
