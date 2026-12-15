package taskprocessor_test

import (
	"context"
	"errors"
	"time"

	"github.com/OutOfStack/game-library/internal/model"
	"github.com/OutOfStack/game-library/internal/pkg/td"
	"github.com/OutOfStack/game-library/internal/repo"
	"go.uber.org/mock/gomock"
)

func (s *TestSuite) TestDoTask_Success() {
	task := model.Task{
		Name:     td.String(),
		Status:   model.IdleTaskStatus,
		RunCount: 0,
		Settings: []byte(`{"lastReleasedAt":"2025-01-01T00:00:00Z"}`),
	}

	taskFn := func(_ context.Context, _ model.TaskSettings) (model.TaskSettings, error) {
		return []byte(`{"lastReleasedAt":"2025-01-02T00:00:00Z"}`), nil
	}

	s.storageMock.EXPECT().RunWithTx(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, f func(context.Context) error) error {
		return f(ctx)
	})
	s.storageMock.EXPECT().GetTask(gomock.Any(), task.Name).Return(task, nil)
	s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(nil)
	s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(nil)

	err := s.provider.DoTask(task.Name, taskFn)

	s.Require().NoError(err)
}

func (s *TestSuite) TestDoTask_SavesResultWithSeparateTimeout() {
	task := model.Task{Name: td.String(), Status: model.IdleTaskStatus}
	taskErr := errors.New("task error")

	var taskDeadline time.Time
	taskFn := func(ctx context.Context, settings model.TaskSettings) (model.TaskSettings, error) {
		taskDeadline, _ = ctx.Deadline()
		return settings, taskErr
	}

	s.storageMock.EXPECT().RunWithTx(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, f func(context.Context) error) error {
		return f(ctx)
	})
	s.storageMock.EXPECT().GetTask(gomock.Any(), task.Name).Return(task, nil)
	gomock.InOrder(
		s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(nil),
		s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, saved model.Task) error {
			// result must not be saved with task context, as it's expired when task times out
			saveDeadline, ok := ctx.Deadline()
			s.True(ok)
			s.NotEqual(taskDeadline, saveDeadline)
			s.Equal(model.ErrorTaskStatus, saved.Status)
			return nil
		}),
	)

	err := s.provider.DoTask(task.Name, taskFn)

	s.Require().NoError(err)
}

func (s *TestSuite) TestDoTask_ErrorOnRunWithTx() {
	taskName := td.String()
	taskFn := func(_ context.Context, settings model.TaskSettings) (model.TaskSettings, error) {
		return settings, nil
	}

	runWithTxErr := errors.New("run with tx error")
	s.storageMock.EXPECT().RunWithTx(gomock.Any(), gomock.Any()).Return(runWithTxErr)

	err := s.provider.DoTask(taskName, taskFn)

	s.Require().ErrorIs(err, runWithTxErr)
}

func (s *TestSuite) TestDoTask_TransactionLocked() {
	taskName := td.String()
	taskFn := func(_ context.Context, settings model.TaskSettings) (model.TaskSettings, error) {
		return settings, nil
	}

	s.storageMock.EXPECT().RunWithTx(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, f func(context.Context) error) error {
		return f(ctx)
	})
	s.storageMock.EXPECT().GetTask(gomock.Any(), taskName).Return(model.Task{}, repo.ErrTransactionLocked)

	err := s.provider.DoTask(taskName, taskFn)

	s.Require().NoError(err)
}

func (s *TestSuite) TestDoTask_ErrorOnUpdateTask() {
	task := model.Task{
		Name:     td.String(),
		Status:   model.IdleTaskStatus,
		RunCount: 0,
		Settings: []byte(`{"lastReleasedAt":"2025-01-01T00:00:00Z"}`),
	}
	updateTaskErr := errors.New("update error")

	s.storageMock.EXPECT().RunWithTx(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, f func(context.Context) error) error {
		return f(ctx)
	})
	s.storageMock.EXPECT().GetTask(gomock.Any(), task.Name).Return(task, nil)
	s.storageMock.EXPECT().UpdateTask(gomock.Any(), gomock.Any()).Return(updateTaskErr)

	taskFn := func(_ context.Context, settings model.TaskSettings) (model.TaskSettings, error) {
		return settings, nil
	}

	err := s.provider.DoTask(task.Name, taskFn)

	s.Require().ErrorIs(err, updateTaskErr)
}
