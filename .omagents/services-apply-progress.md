# SDD ledger — plan: services declarative apply final design (conversation, 2026-11-06)

Workspace: direct edits in controller, controller-sdk-go, workflow-cli main checkouts with explicit user consent; no worktrees and no git commits.
Spec: the final design approved in this conversation: ptype is the only public identity; ports are declarative; info adds read-only domain; public API/CLI expose neither Service name nor port name; controller uses Gateway/Route-style upsert and JSON Schema.
Tasks: 1) Controller contract + tests; 2) SDK types/methods + tests; 3) CLI commands/coder/completion/i18n + tests; 4) cross-repo verification and fresh review.

Pre-flight: Controller produces standard paginated list and detail GET/PUT/DELETE; SDK consumes those exact response shapes and produces List/Apply/Info/Delete; CLI consumes ServiceUpdateRequest, ServiceInfo, ServicePort and the four SDK methods. No interface conflict found.
Ruling: Work in place on main because the user explicitly selected direct current-directory edits — cost if wrong: changes are not branch-isolated.
Ruling: Do not commit or push without later explicit confirmation — cost if wrong: final CLI SDK pseudo-version pinning requires a separate confirmed SDK commit.
Task 1: Controller targeted tests 34/34 passed; full 509-test suite running in existing container image.
Task 2: complete (SDK api/services.go + services/services.go + tests; go test ./... and go vet ./... passed).
Ruling: Use /tmp/opencode/services-apply/go.work with GOFLAGS=-mod=mod for CLI development against the local SDK — avoids a forbidden go.mod replace before the user confirms an SDK commit — cost if wrong: final build still needs the normal pseudo-version bump after that commit.
Ruling: Go 1.27 workspace mode rejected GOFLAGS=-mod=mod, so CLI verification used GOWORK=/tmp/opencode/services-apply/go.work without GOFLAGS — cost if wrong: the final no-workspace build still requires the SDK pseudo-version pin.
Task 1: complete (Controller full suite 512/512 passed; test-style and git diff --check passed).
Task 3: implementation complete except SDK pseudo-version pin (CLI go test ./..., go vet ./..., go build ./..., en/zh help all passed with the temporary go.work).
Final review: no Critical findings; one Important finding that SDK go.mod/go.sum contained unrelated Go/dependency upgrades.
Final: fixed unrelated SDK module metadata — restored exact HEAD go.mod/go.sum and verified git diff --exit-code -- go.mod go.sum; remaining SDK diff is only api/services.go, services/services.go, services/services_test.go.
Task 4: complete (Builder added at user request and pinned to the same SDK; controller 512/512, SDK full tests/vet, CLI full tests/vet/build without workspace, Builder container tests/vet/build all passed).
Final: minor (deferred): Builder test-style reports two pre-existing staticcheck SA1019 warnings in untouched pkg/k8s/watch.go:50-51; Builder race-enabled container tests, go vet and go build passed.
Pushed: controller-sdk-go 22de2576cc47e7078d9c019ef56c8ddbe48a0409; controller 5b5882e2cfbc60cb7ecc58bd8830e1e353f6032f; workflow-cli aa45b8cbfb77f049ddb580611b32c00777469ffa; builder 5d157e65ccadc9c861012273b0487d33913611e7. All use feat(services): switch to declarative apply API.
Final worktrees: SDK and Builder clean; controller only pre-existing untracked docs/; workflow-cli only agent-local untracked .omagents/. No vendor or scratch files committed.
Follow-up: user-upgraded SDK go.mod/go.sum passed go mod tidy, go test ./..., go vet ./..., go build ./.... Amended and force-with-lease pushed SDK as 8d7d754f03497b1ecb753a239f579ac8a1def8fd. Builder and workflow-cli pinned v0.0.0-20261106131338-8d7d754f0349, passed all verification, amended and force-with-lease pushed as 38e7dd28cc9dfcd8a0c58d37d417b3858a4a52b4 and 0309bcdd2c0b52712a459a3b0597bb0462d4143b. Controller unchanged at 5b5882e2. HEAD and origin/main match in all four repos.
