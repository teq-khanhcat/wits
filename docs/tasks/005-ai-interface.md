# 005 AI interface and test double

Tasks: Define a shared interface in `src/ai` for the bot actions required by the MVP and create a controllable fake/mock for tests. Design the input to contain only the acting bot's secret and the minimum required public information.

Depends on: 002.

Done when: Use cases can replace real AI with the fake without network calls or an API key; the input type does not accept the full internal game state; and AI errors are represented explicitly rather than converted into false-success actions.
