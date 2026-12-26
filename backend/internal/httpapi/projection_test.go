package httpapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/teq-khanhcat/wits/backend/internal/game"
)

func TestProjectGameHidesAllRolesAndBotWordsUntilFinished(t *testing.T) {
	state := projectionTestGame(t)

	view, err := ProjectGame(state)
	if err != nil {
		t.Fatalf("ProjectGame() error = %v", err)
	}
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("Marshal(view) error = %v", err)
	}
	response := string(encoded)
	if !strings.Contains(response, "player-word") {
		t.Fatalf("player's word missing from projection: %s", response)
	}
	if !view.AvailableActions.CanDescribe || view.AvailableActions.CanVote {
		t.Fatalf("initial available actions = %+v, want description only", view.AvailableActions)
	}
	if strings.Contains(response, `"role"`) {
		t.Fatalf("role field leaked before game end: %s", response)
	}
	for _, actor := range state.Actors[1:] {
		if strings.Contains(response, state.Secrets[actor.ID].Word) {
			t.Errorf("word for %q leaked before game end: %s", actor.ID, response)
		}
	}
}

func TestProjectGameUsesLowerCamelCaseForPublicHistory(t *testing.T) {
	state := projectionTestGame(t)
	state.Descriptions = []game.Description{{
		Round: 1, TieBreakAttempt: 0, ActorID: playerActorID, Text: "clue",
	}}
	state.ResolvedVoteRounds = []game.ResolvedVoteRound{{
		Round: 1,
		Votes: []game.Vote{{VoterID: playerActorID, TargetID: "bot-1"}},
	}}

	view, err := ProjectGame(state)
	if err != nil {
		t.Fatalf("ProjectGame() error = %v", err)
	}
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("Marshal(view) error = %v", err)
	}
	response := string(encoded)
	for _, field := range []string{
		`"round":1`,
		`"tieBreakAttempt":0`,
		`"actorId":"player"`,
		`"voterId":"player"`,
		`"targetId":"bot-1"`,
	} {
		if !strings.Contains(response, field) {
			t.Errorf("public history omitted %s: %s", field, response)
		}
	}
	if strings.Contains(response, `"Round"`) || strings.Contains(response, `"ActorID"`) {
		t.Fatalf("public history used Go field names instead of JSON names: %s", response)
	}
}

func TestProjectGameOffersOnlyEligibleVoteTargets(t *testing.T) {
	state := projectionTestGame(t)
	state.Phase = game.PhaseVoting
	state.EligibleVoterIDs = append([]game.ActorID(nil), state.AliveActorIDs...)

	view, err := ProjectGame(state)
	if err != nil {
		t.Fatalf("ProjectGame() error = %v", err)
	}
	if !view.AvailableActions.CanVote ||
		len(view.AvailableActions.VoteTargets) != game.ActorCount-1 {
		t.Fatalf("voting actions = %+v, want all living actors except player", view.AvailableActions)
	}
	for _, targetID := range view.AvailableActions.VoteTargets {
		if targetID == playerActorID {
			t.Fatal("available vote targets include the player")
		}
	}

	state.CurrentVotes = []game.Vote{{VoterID: playerActorID, TargetID: "bot-1"}}
	view, err = ProjectGame(state)
	if err != nil {
		t.Fatalf("ProjectGame() after vote error = %v", err)
	}
	if view.AvailableActions.CanVote || len(view.AvailableActions.VoteTargets) != 0 {
		t.Fatalf("actions after voting = %+v, want no further vote", view.AvailableActions)
	}
}

func TestProjectGameMarksPendingBotTurnsForManualRetry(t *testing.T) {
	state := projectionTestGame(t)
	state.DescriptionOrder = []game.ActorID{"bot-1", playerActorID}
	state.DescriptionOrder = append(state.DescriptionOrder, state.AliveActorIDs[2:]...)

	view, err := ProjectGame(state)
	if err != nil {
		t.Fatalf("ProjectGame() error = %v", err)
	}
	if !view.AvailableActions.CanRetryBotTurn || view.AvailableActions.CanDescribe {
		t.Fatalf("actions before bot description = %+v, want retry only", view.AvailableActions)
	}

	state.Descriptions = []game.Description{{
		Round: 1, TieBreakAttempt: 0, ActorID: state.DescriptionOrder[0], Text: "clue",
	}}
	view, err = ProjectGame(state)
	if err != nil {
		t.Fatalf("ProjectGame() after bot description error = %v", err)
	}
	if view.AvailableActions.CanRetryBotTurn || !view.AvailableActions.CanDescribe {
		t.Fatalf("actions on player's turn = %+v, want description only", view.AvailableActions)
	}
}

func TestProjectGameOffersContinueActionWhileTieBreakIsPending(t *testing.T) {
	state := projectionTestGame(t)
	state.Phase = game.PhaseTieBreakPending
	state.TieBreakAttempt = 1
	state.TiedActorIDs = []game.ActorID{"bot-1", "bot-2"}

	view, err := ProjectGame(state)
	if err != nil {
		t.Fatalf("ProjectGame() error = %v", err)
	}
	actions := view.AvailableActions
	if !actions.CanContinueTieBreak ||
		actions.CanDescribe ||
		actions.CanVote ||
		actions.CanRetryBotTurn {
		t.Fatalf("pending tie-break actions = %+v; want continue only", actions)
	}
}

func TestProjectGameRevealsEveryActorSecretAfterFinished(t *testing.T) {
	state := projectionTestGame(t)
	state.Phase = game.PhaseFinished
	state.Outcome = &game.GameOutcome{
		Winner: game.TeamCivilians, EliminatedActorID: "bot-1",
	}

	view, err := ProjectGame(state)
	if err != nil {
		t.Fatalf("ProjectGame() error = %v", err)
	}
	if view.Result == nil {
		t.Fatal("finished game projection has no result")
	}
	if got, want := len(view.Result.Actors), game.ActorCount; got != want {
		t.Fatalf("result actors = %d, want %d", got, want)
	}
	for index, actor := range state.Actors {
		resultActor := view.Result.Actors[index]
		secret := state.Secrets[actor.ID]
		if resultActor.ID != actor.ID || resultActor.Role != secret.Role || resultActor.Word != secret.Word {
			t.Errorf("result actor %q = %+v, want role %q and word %q",
				actor.ID, resultActor, secret.Role, secret.Word)
		}
	}
}

func TestProjectGameOmitsWinnerWhenMainPlayerIsEliminated(t *testing.T) {
	state := projectionTestGame(t)
	state.Actors[0].Name = "Returning player"
	state.Phase = game.PhaseFinished
	state.AliveActorIDs = state.AliveActorIDs[1:]
	state.EliminatedActorIDs = []game.ActorID{playerActorID}
	state.Outcome = &game.GameOutcome{EliminatedActorID: playerActorID}

	view, err := ProjectGame(state)
	if err != nil {
		t.Fatalf("ProjectGame() error = %v", err)
	}
	if view.Result == nil ||
		view.PlayerName != "Returning player" ||
		view.Result.Winner != nil ||
		len(view.Result.Actors) != 0 ||
		len(view.Actors) != 0 ||
		view.PlayerWord != "" ||
		len(view.Descriptions) != 0 ||
		len(view.VoteHistory) != 0 {
		t.Fatalf("result = %+v, want a finished result without a winner", view.Result)
	}
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("Marshal(view) error = %v", err)
	}
	response := string(encoded)
	if strings.Contains(response, `"winner"`) {
		t.Fatalf("result unexpectedly contains a winner: %s", encoded)
	}
	for _, secret := range []string{"player-word", "bot-spy-word"} {
		if strings.Contains(response, secret) {
			t.Fatalf("player-elimination response disclosed secret %q: %s", secret, response)
		}
	}
}

func projectionTestGame(t *testing.T) game.GameState {
	t.Helper()
	actors := make([]game.Actor, game.ActorCount)
	order := make([]game.ActorID, game.ActorCount)
	for index := range actors {
		actorID := game.ActorID(fmt.Sprintf("bot-%d", index))
		if index == 0 {
			actorID = playerActorID
		}
		actors[index] = game.Actor{ID: actorID, Name: string(actorID)}
		order[index] = actorID
	}
	state, err := game.CreateGameState(game.CreateGameInput{
		Actors: actors, SpyActorIDs: []game.ActorID{"bot-1", "bot-2", "bot-3", "bot-4"}, CivilianWord: "player-word",
		SpyWord: "bot-spy-word", DescriptionOrder: order,
	})
	if err != nil {
		t.Fatalf("CreateGameState() error = %v", err)
	}
	for _, actor := range state.Actors[1:] {
		secret := state.Secrets[actor.ID]
		secret.Word = fmt.Sprintf("private-word-%s", actor.ID)
		state.Secrets[actor.ID] = secret
	}
	return state
}
