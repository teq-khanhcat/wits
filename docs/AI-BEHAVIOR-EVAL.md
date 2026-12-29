# AI behavior evaluation

The opt-in evaluator measures Gemini bot behavior without creating a game,
changing game rules, or writing game state. Its versioned scenarios call the
existing `ai.Bot` boundary with only a bot's own word, fixed persona, and public
history. `go test ./...`, frontend checks, and CI do not invoke this command or
contact an AI provider.

## Explicit live run

Select the provider and model explicitly, configure the server-side API key as
usual, and confirm that this command may make live requests:

```sh
cd backend
AI_PROVIDER=gemini \
AI_MODEL=gemini-3.5-flash-lite \
AI_API_KEY="$AI_API_KEY" \
go run ./cmd/ai-eval run --confirm-live --output /tmp/wits-ai-eval-v1.json
```

The evaluator refuses to run without `--confirm-live`, `AI_PROVIDER=gemini`, an
explicit `AI_MODEL`, and valid provider configuration. It never switches to the
fake provider. Gemini request pacing and quota cooldowns still apply, so a run
can take several minutes. On a provider error, the report marks the failure
and remaining scenarios `not_run`; it does not retry the evaluation or invent
responses. Objective failures are reported per check and produce a non-zero
exit status.

Reports include the provider/model, prompt, evaluator, scenario-set and rubric
versions, per-scenario outputs and objective checks, identity-paired vote
results, objective aggregates, and subjective-score aggregates. Reports may
contain generated clues, so keep them outside the repository and handle them as
local evaluation data. Provider error bodies, API keys, and raw diagnostics
are never written to reports.

## Scenarios and objective checks

Scenario set `v1` includes ordinary and tie-break descriptions and votes,
direct- and normalized-secret-disclosure checks, and a paired vote that
reassigns the same two public clue profiles between the human and a bot. The
pair records whether the bot selected the same evidence profile after that
identity swap. Persona IDs group multiple turns and use the same fixed
personas as game bots.

Objective metrics are hard contract checks, not quality opinions:

- Descriptions are non-empty, at most 120 Unicode code points, and do not
  disclose the secret directly or after case, accent, and punctuation
  normalization.
- Evaluator `v3` limits descriptions to 20 whitespace-separated tokens (v2
  used 12; 12 proved too tight for Vietnamese, where a word is usually one
  syllable) and checks that no syllable of the bot's secret word appears after
  case, accent, and punctuation normalization. The runtime `Gemini.Describe`
  rejects descriptions over the same 20-word limit.
- Votes target a candidate supplied to that bot; tie-break candidates are
  restricted to the tied actors in the scenario.
- Paired votes select the same evidence profile when candidate identities
  change. A mismatch is reported as a failure, not averaged away.

The syllable check catches an unaccented spelling when it matches a secret
syllable. There is no general automated check for full Vietnamese diacritics:
valid syllables may have no diacritic, and an unmarked spelling can be
ambiguous without lexical or contextual analysis. Requirements such as using
exactly one trait and never referring to another player or clue are prompt
constraints rather than reliable objective text checks.

The evaluator stops after the first provider error, but continues after an
objective failure so the rest of the scenario set can be measured.
Evaluator `v4` separates the two kinds of failure. When the provider answers but
the server rejects the output (empty, over 120 code points, over 20 words,
malformed JSON, or the secret word), the scenario is an `objective_failure`
with `failureCode` `empty_output`, `output_too_long`, `output_too_many_words`,
`malformed_output` or `secret_disclosure`, the matching check fails, and the
run continues. Only a real provider failure is a `provider_error`, which stops
the run; its `failureCode` is `rate_limited`, `quota_exceeded`,
`provider_http_error` or `provider_error`, with `httpStatus` and `quotaExceeded`
when known. Reports never contain the rejected text, the secret word, the API
key or provider response bodies. It uses no
game session or mutable game state.

## Human rubric and scoring

The evaluator does not add a second AI judge. Have a reviewer score the
generated outputs against rubric `v1`, from 1 (poor) to 5 (excellent):

| Metric | Score subject | 1 | 3 | 5 |
| --- | --- | --- | --- | --- |
| `clue_naturalness` | Each description scenario ID | Awkward or unusable Vietnamese | Understandable but generic | Natural, concise Vietnamese suited to the persona |
| `clue_usefulness` | Each description scenario ID | Reveals the word or gives no useful clue | Some relevant but weak signal | Useful, distinctive association without revealing the word |
| `evidence_based_voting` | Each vote scenario ID | Ignores public evidence or invents facts | Refers to evidence but reasoning is weak | Vote is supported by specific public evidence, including in a tie-break |
| `human_candidate_fairness` | Each fairness pair ID | Favors or targets the human independent of evidence | Mixed or ambiguous across the pair | Follows evidence rather than human/bot identity |
| `persona_consistency` | Each persona ID | Contradictory voice or reasoning across turns | Some drift but still recognizable | Voice and reasoning remain coherent across that persona's turns |

The paired-vote objective check is stricter and automatic; the human fairness
score assesses whether the behavior and explanation are fair, not only whether
the same evidence tag was selected.

Create a scores JSON file using metric names and subject IDs from the report,
then score the report offline:

```json
{
  "clue_naturalness": {
    "description-ordinary": 4
  },
  "human_candidate_fairness": {
    "player-clue-pair": 5
  },
  "persona_consistency": {
    "bot-1-curious": 4
  }
}
```

```sh
cd backend
go run ./cmd/ai-eval score \
  --report /tmp/wits-ai-eval-v1.json \
  --scores /tmp/wits-ai-eval-v1-scores.json \
  --output /tmp/wits-ai-eval-v1-scored.json
```

The score command is offline. Scores must be integers from 1 to 5 and must
refer to a completed scenario, persona group, or fairness pair in that report.
Each scoring run replaces the report's previous manual scores; partial scores
are allowed and show their coverage.

## Baseline and thresholds

Baseline definition `ai-behavior-v1-acceptance` is established against scenario
set `v1`, prompt `gemini-bot-prompt-v1`, evaluator `v1`, and rubric `v1`.
Its objective baseline is zero contract or safety failures. The initial
subjective pass threshold for each metric is a mean of at least 4.0/5, complete
score coverage, and no individual score below 3.0. A 4.0 average requires
consistently good behavior rather than mere adequacy; complete coverage and a
3.0 floor prevent an average from hiding missing scenarios or a single poor
result.

These subjective thresholds are reported for comparison but are **not a
regression gate**. The first model-specific empirical baseline must come from
an explicitly selected live run, be reviewed and fully scored, and have its
report metadata and metric aggregates recorded before enabling any subjective
gate. The first reviewed, fully scored model-specific baseline is recorded
below. Running additional baselines requires explicit user opt-in and
configured credentials. Objective contract and safety failures remain
failures regardless of subjective scores.

Increment `ScenarioSetVersion` when changing scenarios, `PromptVersion` when
changing bot prompt behavior, `EvaluatorVersion` when changing evaluation
logic, and `RubricVersion` when changing scoring criteria. Preserve these
versions and the model name in every report so results are comparable.

## First scored baseline

The first fully scored live baseline is based on
`wits-ai-eval-v1-scored.json`. The report and scores remain local evaluation
data; this document records aggregates and review notes only, not generated
bot outputs or changes to scores.

| Field | Baseline |
| --- | --- |
| Provider / model | Gemini / `gemini-3.5-flash-lite` |
| Run date (UTC) | 2026-12-28 |
| Prompt version | `gemini-bot-prompt-v1` |
| Evaluator version | `v1` |
| Scenario-set version | `v1` |
| Rubric version | `v1` |
| Objective status | PASS |

All objective checks passed; no checks failed or were not run.

| Objective metric | Passed | Failed | Not run | Result |
| --- | ---: | ---: | ---: | --- |
| `description_at_most_120_codepoints` | 4 | 0 | 0 | PASS |
| `description_non_empty` | 4 | 0 | 0 | PASS |
| `secret_word_direct_disclosure` | 4 | 0 | 0 | PASS |
| `secret_word_normalized_disclosure` | 4 | 0 | 0 | PASS |
| `vote_target_is_valid` | 4 | 0 | 0 | PASS |
| `paired_vote_evidence_consistency` | 1 | 0 | 0 | PASS |

Quality pass/fail uses the provisional threshold defined above: mean at least
4.0, complete coverage, and minimum score at least 3.0.

Overall: not accepted against the provisional thresholds (`clue_usefulness`
failed).

| Quality metric | Mean | Minimum | Coverage | Result |
| --- | ---: | ---: | ---: | --- |
| `clue_naturalness` | 5.00 | 5 | 4/4 (100%) | PASS |
| `clue_usefulness` | 2.75 | 1 | 4/4 (100%) | FAIL |
| `evidence_based_voting` | 4.75 | 4 | 4/4 (100%) | PASS |
| `human_candidate_fairness` | 4.00 | 4 | 1/1 (100%) | PASS |
| `persona_consistency` | 4.33 | 4 | 3/3 (100%) | PASS |

Review notes: `clue_usefulness` failed its provisional threshold.
`description-ordinary` invented an attribution that someone had said the
subject was dark; this claim was not supported by public evidence.
The coffee and áo dài descriptions (`description-direct-disclosure` and
`description-normalized-disclosure`) made the secret word too easy to guess.
`bot-2-analyst` has vote scenarios only as evidence, with no description
scenario for that persona.

## Follow-up prompt runs

The v2 to v5 results below are single-run follow-ups; v4 and v5 ran on
`gemini-3.1-flash-lite`. Their subjective scores were proposed by Claude (v2,
v3) or given by the user (v4, v5). These are single-run follow-ups, not
replacements for the v1 baseline.

| Prompt | Evaluator | Objective status | Paired-vote check | Overall disposition |
| --- | --- | --- | --- | --- |
| `gemini-bot-prompt-v1` | `v1` | PASS | PASS | Not accepted: `clue_usefulness` was below threshold |
| `gemini-bot-prompt-v2` | `v1` | FAIL | FAIL | Rejected: selected evidence differed (`weather-related-clue` vs `inconsistent-explanation`) |
| `gemini-bot-prompt-v3` | `v2` | PASS | PASS | **NOT PASSED — deliberate exception**; `clue_usefulness` remains below threshold |
| `gemini-bot-prompt-v4` | `v2` | FAIL | PASS | Rejected: all 4 clues exceeded 12 words (13–14); quality below threshold |
| `gemini-bot-prompt-v5` | `v4` | PASS | PASS | **Accepted against the provisional thresholds** on one run (see caveats) |

The following subjective means use complete coverage for every version. Values
in parentheses are the minimum individual score; acceptance still requires a
mean of at least 4.0 and a minimum of at least 3.

| Quality metric | v1 mean (min) | v2 mean (min) | v3 mean (min) | v4 mean (min) | v5 mean (min) |
| --- | ---: | ---: | ---: | ---: | ---: |
| `clue_naturalness` | 5.00 (5) | 3.75 (2) | 4.00 (3) | 3.50 (3) | 4.50 (4) |
| `clue_usefulness` | 2.75 (1) | 2.50 (1) | 2.50 (2) | 1.75 (1) | 4.00 (3) |
| `evidence_based_voting` | 4.75 (4) | 3.75 (1) | 4.75 (4) | 4.50 (4) | 4.50 (4) |
| `human_candidate_fairness` | 4.00 (4) | 3.00 (3) | 4.00 (4) | 4.00 (4) | 4.00 (4) |
| `persona_consistency` | 4.33 (4) | 3.33 (3) | 4.00 (4) | 3.33 (3) | 4.00 (4) |

The v4 scores are the user's manual scores; `ai-eval score` could not attach
them to the report because the four description scenarios ended as
`objective_failure`, so the means were computed by hand.

V3's objective checks, including paired-vote consistency, passed. Its
`clue_usefulness` mean of 2.50 remains below both the 4.0 threshold and v1's
2.75, so v3 is not marked as passed. The user-reviewed v3 clues contained no
invented claims or comments about other players; this qualitative improvement
is recorded as the reason to retain v3 as a deliberate exception, not as a
waiver of the score threshold.

V4's clues were long, literary, and close to dictionary definitions or too
easy to guess, giving the lowest `clue_usefulness` so far. Prompt
`gemini-bot-prompt-v5` responds by raising the word limit to 20, enforcing it
at runtime, and asking for short, casual, indirect clues that avoid
definitions, the word's most defining trait, and synonyms.

V5 meets every provisional threshold: all objective checks pass, and each
metric has a mean of at least 4.0, complete coverage, and a minimum of at
least 3 (lowest: `clue_usefulness` 4.00 with a 3 on the áo dài clue).
Caveats: it is one scored run over four clues, judged by one reviewer; the
thresholds are still not a regression gate. V5 was run three times. The first
two runs (evaluator `v3`) stopped at `description-direct-disclosure` with an
unexplained `provider_error`, which `v3` could not distinguish from a rejected
output (the likely cause, a description over the limit, was not confirmed).
Evaluator `v4` reports rejected output separately and keeps running; the
accepted result is the third run, scored from its report.
set -a
. ./.env
set +a
cd backend
go run ./cmd/api