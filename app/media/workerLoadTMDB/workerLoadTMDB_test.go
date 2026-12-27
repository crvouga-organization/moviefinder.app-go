package workerLoadTMDB

import (
	"context"
	"database/sql"
	"log/slog"
	"movieFinder/app/appDB"
	"movieFinder/app/entityDB"
	"movieFinder/lib/tmdbAPI"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	// Setup test dependencies
	logger := slog.Default()
	db := &sql.DB{}
	upsertEntity := &entityDB.UpsertEntity{}
	tmdbClient := &tmdbAPI.Client{}

	// Create new worker
	worker := New(logger, db, upsertEntity, tmdbClient)

	// Verify worker and its components are initialized
	if worker == nil {
		t.Error("Expected worker to not be nil")
	}

	if worker.logger == nil {
		t.Error("Expected logger to be initialized")
	}

	if worker.workerLoadTMDBConfiguration == nil {
		t.Error("Expected configuration worker to be initialized")
	}

	if worker.workerLoadTMDBGenresMovie == nil {
		t.Error("Expected genres worker to be initialized")
	}

	if worker.workerLoadTMDBMovieDetails == nil {
		t.Error("Expected movie details worker to be initialized")
	}

	if worker.workerLoadTMDBDiscoverMovie == nil {
		t.Error("Expected discover movie worker to be initialized")
	}
}

func TestStart(t *testing.T) {
	pg := appDB.New(slog.Default())
	t.Cleanup(func() { pg.DB.Close() })
	worker := New(slog.Default(), pg.DB, &entityDB.UpsertEntity{}, &tmdbAPI.Client{})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := worker.Start(ctx)
	if done == nil {
		t.Fatal("Expected a completion channel")
	}
	select {
	case <-done:
		t.Fatal("Worker exited before cancellation")
	case <-time.After(100 * time.Millisecond):
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Worker did not respond to parent cancellation")
	}
}

func TestStop(t *testing.T) {
	// Setup test dependencies
	logger := slog.Default()
	db := appDB.New(logger).DB
	t.Cleanup(func() { db.Close() })
	upsertEntity := &entityDB.UpsertEntity{}
	tmdbClient := &tmdbAPI.Client{}

	worker := New(logger, db, upsertEntity, tmdbClient)

	// Start the worker
	done := worker.Start(t.Context())

	// Stop the worker
	worker.Stop()

	// Verify the worker stops gracefully
	select {
	case <-done:
		// Worker stopped as expected
	case <-time.After(1 * time.Second):
		t.Error("Expected worker to stop within 1 second")
	}
}
