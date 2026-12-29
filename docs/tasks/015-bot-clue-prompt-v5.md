# 015 Bot clue prompt v5

Tasks: Improve the Gemini bot's description prompt after the reviewed v4 scores (`clue_naturalness` 3.50, `clue_usefulness` 1.75, `persona_consistency` 3.33). Clues must be short, plain, casual Vietnamese, give one indirect clue (a feeling, situation, habit or association), and must not read like a dictionary definition, state the word's category, rely on its most famous trait, or use synonyms of the secret word. Raise the description limit from 12 to 20 whitespace-separated words, because 12 words proved too tight for Vietnamese. Enforce the limit at runtime in `Gemini.Describe` as well as in the evaluator. Bump `PromptVersion` to `gemini-bot-prompt-v5` and `EvaluatorVersion` to `v3` (the word-count check is renamed `description_at_most_20_words`); keep the scenario set and rubric, including their versions, unchanged. Do not run the live evaluator.

Depends on: 008, 009, 012, 013, 014.

Done when: The description prompt explicitly states all new constraints and the 20-word limit; `Gemini.Describe` rejects a description of more than 20 words without saving anything; the evaluator reports the 20-word check; focused offline tests cover the prompt text, the 20/21-word boundary at runtime and in the evaluator; scenarios and rubric are unchanged; Go `gofmt`, `go vet` and `go test` pass; and no live evaluation or provider request is made.

Follow-up: two live v5 runs failed with an unexplained `provider_error`. `EvaluatorVersion` is now `v4`: output rejected by `Gemini.Describe` (empty, over 120 characters, over 20 words, malformed JSON, secret-word disclosure) gets a specific failure code and is reported as `objective_failure` while the run continues; real provider failures are reported as `provider_error` with `rate_limited`, `quota_exceeded` or `provider_http_error` where known. Limits, prompt and scenarios were not changed.

Result: the third live run passed every objective check and met the provisional thresholds (naturalness 4.50, usefulness 4.00, voting 4.50, fairness 4.00, persona 4.00). This is one run over four clues scored by one reviewer, so it is not a regression gate.
