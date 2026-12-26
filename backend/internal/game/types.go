package game

type ActorID string

const MainPlayerActorID ActorID = "player"

type ActorRole string

const (
	RoleCivilian ActorRole = "civilian"
	RoleSpy      ActorRole = "spy"
)

type WinningTeam string

const (
	TeamCivilians WinningTeam = "civilians"
	TeamSpy       WinningTeam = "spy"
)

type GamePhase string

const (
	PhaseDescribing      GamePhase = "describing"
	PhaseVoting          GamePhase = "voting"
	PhaseTieBreakPending GamePhase = "tieBreakPending"
	PhaseRoundComplete   GamePhase = "roundComplete"
	PhaseFinished        GamePhase = "finished"
)

type TieBreakAttempt uint8

const MaxTieBreakAttempt TieBreakAttempt = 2

type Actor struct {
	ID   ActorID
	Name string
}

type ActorSecret struct {
	Role ActorRole
	Word string
}

type Description struct {
	Round           int
	TieBreakAttempt TieBreakAttempt
	ActorID         ActorID
	Text            string
}

type Vote struct {
	VoterID  ActorID
	TargetID ActorID
}

type ResolvedVoteRound struct {
	Round           int
	TieBreakAttempt TieBreakAttempt
	Votes           []Vote
	TiedActorIDs    []ActorID
}

type GameOutcome struct {
	Winner            WinningTeam
	EliminatedActorID ActorID
}

type GameState struct {
	Actors             []Actor
	Secrets            map[ActorID]ActorSecret
	AliveActorIDs      []ActorID
	EliminatedActorIDs []ActorID
	Phase              GamePhase
	Round              int
	TieBreakAttempt    TieBreakAttempt
	TiedActorIDs       []ActorID
	DescriptionOrder   []ActorID
	Descriptions       []Description
	EligibleVoterIDs   []ActorID
	CurrentVotes       []Vote
	ResolvedVoteRounds []ResolvedVoteRound
	Outcome            *GameOutcome
}

type GameErrorCode string

const (
	ErrInvalidSetup         GameErrorCode = "invalid-setup"
	ErrInvalidState         GameErrorCode = "invalid-state"
	ErrInvalidPhase         GameErrorCode = "invalid-phase"
	ErrInvalidTurnOrder     GameErrorCode = "invalid-turn-order"
	ErrNotYourTurn          GameErrorCode = "not-your-turn"
	ErrActorNotAlive        GameErrorCode = "actor-not-alive"
	ErrIneligibleVoter      GameErrorCode = "ineligible-voter"
	ErrDuplicateAction      GameErrorCode = "duplicate-action"
	ErrInvalidDescription   GameErrorCode = "invalid-description"
	ErrSelfVote             GameErrorCode = "self-vote"
	ErrInvalidTarget        GameErrorCode = "invalid-target"
	ErrVotesIncomplete      GameErrorCode = "votes-incomplete"
	ErrEliminationUncertain GameErrorCode = "elimination-uncertain"
	ErrMissingTurnOrder     GameErrorCode = "missing-turn-order"
	ErrMissingRandomChoice  GameErrorCode = "missing-random-choice"
	ErrInvalidRandomChoice  GameErrorCode = "invalid-random-choice"
)

type GameError struct {
	Code    GameErrorCode
	Message string
}

func (e *GameError) Error() string {
	return e.Message
}

type CreateGameInput struct {
	Actors           []Actor
	SpyActorIDs      []ActorID
	CivilianWord     string
	SpyWord          string
	DescriptionOrder []ActorID
}

type ResolveVoteInput struct {
	TieBreakOrder           []ActorID
	RandomEliminationChoice ActorID
}
