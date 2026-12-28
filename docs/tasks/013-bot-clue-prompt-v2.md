# 013 Bot clue prompt v2

Tasks: Improve the Gemini bot's description prompt so each clue focuses on one trait, gives a useful but indirect signal without making the bot's secret word obvious, and never attributes a statement or action to another player unless it appears in the supplied public history. Preserve the existing response format, secret-disclosure validation, and vote behavior. Bump `PromptVersion` to `gemini-bot-prompt-v2`; keep the scenario set and rubric, including their versions, unchanged. Do not run the live evaluator.

Depends on: 008, 009, 012.

Done when: The description prompt explicitly enforces all three clue constraints; focused offline tests verify those instructions and report the v2 prompt version with scenario-set and rubric versions still at `v1`; the scenario definitions and rubric are unchanged; and no live evaluation or provider request is made.
