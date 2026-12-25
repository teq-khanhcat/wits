package postgres

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/teq-khanhcat/wits/backend/internal/app"
	"github.com/teq-khanhcat/wits/backend/internal/game"
	"github.com/teq-khanhcat/wits/backend/internal/session"
	"github.com/teq-khanhcat/wits/backend/migrations"
)

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrGameNotFound    = errors.New("current game not found")
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) (*Store, error) {
	if pool == nil {
		return nil, errors.New("PostgreSQL pool must not be nil")
	}
	return &Store{pool: pool}, nil
}

func (store *Store) Migrate(ctx context.Context) error {
	database := stdlib.OpenDBFromPool(store.pool)
	defer database.Close()

	goose.SetBaseFS(migrations.Files)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("configure goose dialect: %w", err)
	}
	if err := goose.UpContext(ctx, database, "."); err != nil {
		return fmt.Errorf("apply PostgreSQL migrations: %w", err)
	}
	return nil
}

func (store *Store) CreateSession(
	ctx context.Context,
	id string,
	tokenHash [sha256.Size]byte,
) error {
	if _, err := store.pool.Exec(ctx,
		`INSERT INTO sessions (id, token_hash) VALUES ($1, $2)`,
		id,
		tokenHash[:],
	); err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

func (store *Store) SessionIDByTokenHash(
	ctx context.Context,
	tokenHash [sha256.Size]byte,
) (string, bool, error) {
	var id string
	err := store.pool.QueryRow(ctx,
		`SELECT id FROM sessions WHERE token_hash = $1`,
		tokenHash[:],
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("find session by cookie token: %w", err)
	}
	return id, true, nil
}

func (store *Store) CreateGame(
	ctx context.Context,
	sessionID string,
	factory app.GameFactory,
) (game.GameState, error) {
	if factory == nil {
		return game.GameState{}, errors.New("game factory must not be nil")
	}
	tx, err := store.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return game.GameState{}, fmt.Errorf("begin game creation: %w", err)
	}
	defer tx.Rollback(ctx)

	var lockedSessionID string
	err = tx.QueryRow(ctx,
		`SELECT id FROM sessions WHERE id = $1 FOR UPDATE`,
		sessionID,
	).Scan(&lockedSessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return game.GameState{}, ErrSessionNotFound
	}
	if err != nil {
		return game.GameState{}, fmt.Errorf("lock session for game creation: %w", err)
	}

	rows, err := tx.Query(ctx,
		`SELECT pair_id FROM session_word_pair_usage WHERE session_id = $1 ORDER BY id`,
		sessionID,
	)
	if err != nil {
		return game.GameState{}, fmt.Errorf("read used word pairs: %w", err)
	}
	var usedPairIDs []string
	for rows.Next() {
		var pairID string
		if err := rows.Scan(&pairID); err != nil {
			rows.Close()
			return game.GameState{}, fmt.Errorf("read used word pair: %w", err)
		}
		usedPairIDs = append(usedPairIDs, pairID)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return game.GameState{}, fmt.Errorf("iterate used word pairs: %w", err)
	}
	rows.Close()

	pairID, state, err := factory(usedPairIDs)
	if err != nil {
		return game.GameState{}, err
	}
	gameID, err := newID(rand.Reader)
	if err != nil {
		return game.GameState{}, fmt.Errorf("generate game ID: %w", err)
	}
	stateJSON, err := json.Marshal(state)
	if err != nil {
		return game.GameState{}, fmt.Errorf("encode game state: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`UPDATE games
		 SET is_current = FALSE, updated_at = now()
		 WHERE session_id = $1 AND is_current`,
		sessionID,
	); err != nil {
		return game.GameState{}, fmt.Errorf("archive previous current game: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO games (id, session_id, pair_id, state) VALUES ($1, $2, $3, $4)`,
		gameID,
		sessionID,
		pairID,
		stateJSON,
	); err != nil {
		return game.GameState{}, fmt.Errorf("persist game state: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO session_word_pair_usage (session_id, pair_id) VALUES ($1, $2)`,
		sessionID,
		pairID,
	); err != nil {
		return game.GameState{}, fmt.Errorf("record used word pair: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return game.GameState{}, fmt.Errorf("commit game creation: %w", err)
	}
	return state, nil
}

func (store *Store) LoadGame(ctx context.Context, sessionID string) (game.GameState, bool, error) {
	var stateJSON []byte
	err := store.pool.QueryRow(ctx,
		`SELECT state FROM games WHERE session_id = $1 AND is_current`,
		sessionID,
	).Scan(&stateJSON)
	if errors.Is(err, pgx.ErrNoRows) {
		return game.GameState{}, false, nil
	}
	if err != nil {
		return game.GameState{}, false, fmt.Errorf("load current game: %w", err)
	}

	var state game.GameState
	if err := json.Unmarshal(stateJSON, &state); err != nil {
		return game.GameState{}, false, fmt.Errorf("decode persisted game state: %w", err)
	}
	return state, true, nil
}

func (store *Store) SaveGame(ctx context.Context, sessionID string, state game.GameState) error {
	stateJSON, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode game state: %w", err)
	}
	tag, err := store.pool.Exec(ctx,
		`UPDATE games SET state = $2, updated_at = now()
		 WHERE session_id = $1 AND is_current`,
		sessionID,
		stateJSON,
	)
	if err != nil {
		return fmt.Errorf("save current game state: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrGameNotFound
	}
	return nil
}

func newID(source io.Reader) (string, error) {
	value := make([]byte, 16)
	if _, err := io.ReadFull(source, value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}

var (
	_ app.GameStore    = (*Store)(nil)
	_ session.Registry = (*Store)(nil)
)
