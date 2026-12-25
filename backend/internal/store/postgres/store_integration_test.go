package postgres_test

import (
	"context"
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/app"
	"github.com/teq-khanhcat/wits/backend/internal/game"
	"github.com/teq-khanhcat/wits/backend/internal/store/postgres"
)

type integrationWordPairs struct {
	pairs []game.WordPair
}

func (source integrationWordPairs) Load() ([]game.WordPair, error) {
	return source.pairs, nil
}

type lastIndexRandom struct{}

func (lastIndexRandom) Intn(n int) int { return n - 1 }

func TestPostgresGameCreationPersistsAndRecoversWithinSession(t *testing.T) {
	ctx := context.Background()
	store, pool := newIntegrationStore(t)

	sessionID := "integration-session"
	tokenHash := sha256.Sum256([]byte("server-issued cookie token"))
	if err := store.CreateSession(ctx, sessionID, tokenHash); err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}
	resolvedID, found, err := store.SessionIDByTokenHash(ctx, tokenHash)
	if err != nil || !found || resolvedID != sessionID {
		t.Fatalf("SessionIDByTokenHash() = %q, %t, %v; want %q, true, nil", resolvedID, found, err, sessionID)
	}

	pairs := integrationWordPairs{pairs: []game.WordPair{{
		ID:           "pair-1",
		Topic:        "Động vật",
		PartOfSpeech: game.WordPartOfSpeechNoun,
		WordA:        "mèo",
		WordB:        "hổ",
	}}}
	service, err := app.NewGameSession(store, pairs, lastIndexRandom{}, integrationBot())
	if err != nil {
		t.Fatalf("NewGameSession() error = %v", err)
	}
	created, err := service.Start(ctx, sessionID, "Player")
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if len(created.Actors) != 8 {
		t.Fatalf("actor count = %d, want 8", len(created.Actors))
	}
	updated, err := game.SubmitDescription(created, created.DescriptionOrder[0], "first clue")
	if err != nil {
		t.Fatalf("SubmitDescription() error = %v", err)
	}
	if err := store.SaveGame(ctx, sessionID, updated); err != nil {
		t.Fatalf("SaveGame() error = %v", err)
	}

	resumed, found, err := service.Resume(ctx, sessionID)
	if err != nil || !found || !reflect.DeepEqual(resumed, updated) {
		t.Fatalf("Resume() found = %t, state matches = %t, error = %v",
			found, reflect.DeepEqual(resumed, updated), err)
	}

	invalidService, err := app.NewGameSession(store, integrationWordPairs{}, lastIndexRandom{}, integrationBot())
	if err != nil {
		t.Fatalf("NewGameSession() with invalid dataset error = %v", err)
	}
	if _, err := invalidService.Start(ctx, sessionID, "Player"); err == nil {
		t.Fatal("Start() with invalid word pairs returned no error")
	}
	afterFailure, found, err := service.Resume(ctx, sessionID)
	if err != nil || !found || !reflect.DeepEqual(afterFailure, updated) {
		t.Fatalf("invalid creation changed persisted game: found = %t, state matches = %t, error = %v",
			found, reflect.DeepEqual(afterFailure, updated), err)
	}

	var storedGames, usedPairs int
	if err := pool.QueryRow(ctx,
		`SELECT
		     (SELECT count(*) FROM games WHERE session_id = $1),
		     (SELECT count(*) FROM session_word_pair_usage WHERE session_id = $1)`,
		sessionID,
	).Scan(&storedGames, &usedPairs); err != nil {
		t.Fatalf("count persisted games and word pairs: %v", err)
	}
	if storedGames != 1 || usedPairs != 1 {
		t.Fatalf("persisted games/word-pair records = %d/%d, want 1/1 after rejected creation",
			storedGames, usedPairs)
	}
}

func integrationBot() *ai.Fake {
	descriptions := make([]ai.DescribeReply, 128)
	votes := make([]ai.VoteReply, 128)
	for index := range descriptions {
		descriptions[index] = ai.DescribeReply{Text: "public clue"}
		votes[index] = ai.VoteReply{TargetID: "player"}
	}
	return &ai.Fake{DescribeReplies: descriptions, VoteReplies: votes}
}

func newIntegrationStore(t *testing.T) (*postgres.Store, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("WITS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set WITS_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	ctx := context.Background()
	adminPool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to PostgreSQL test database: %v", err)
	}
	t.Cleanup(adminPool.Close)

	var suffix [8]byte
	if _, err := cryptorand.Read(suffix[:]); err != nil {
		t.Fatalf("generate PostgreSQL test schema: %v", err)
	}
	schema := "wits_test_" + hex.EncodeToString(suffix[:])
	if _, err := adminPool.Exec(ctx, `CREATE SCHEMA "`+schema+`"`); err != nil {
		t.Fatalf("create PostgreSQL test schema: %v", err)
	}

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse PostgreSQL test database URL: %v", err)
	}
	if config.ConnConfig.RuntimeParams == nil {
		config.ConnConfig.RuntimeParams = make(map[string]string)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("connect to isolated PostgreSQL test schema: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		if _, err := adminPool.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`); err != nil {
			t.Errorf("drop PostgreSQL test schema: %v", err)
		}
	})

	store, err := postgres.New(pool)
	if err != nil {
		t.Fatalf("create PostgreSQL store: %v", err)
	}
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("migrate PostgreSQL test schema: %v", err)
	}
	return store, pool
}
