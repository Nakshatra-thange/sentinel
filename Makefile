ifeq ($(SENTINEL_PRIVATE_CLUSTER),)
include .env.example
-include .env
else
saved_url := $(DATABASE_URL)
include .env.example
DATABASE_URL := $(saved_url)
endif
export
unexport gemini_API_KEY sarvam_API_KEY GEMINI_API_KEY SARVAM_API_KEY
.PHONY: deps up migrate seed api worker generate test integration race acceptance status stop build verify phase1-up phase1-test phase1-smoke
deps:
	cd backend && go mod download
up:
	docker compose up -d --wait db
migrate seed api worker policies:
	cd backend && go run ./cmd/sentinel $@
generate:
	cd backend && go run ./cmd/eventgen $(ARGS)
test:
	cd backend && go test -count=1 ./...
integration:
	cd backend && INTEGRATION=1 go test -count=1 -v ./internal/integration
race:
	cd backend && INTEGRATION=1 go test -count=1 -race ./...
acceptance:
	cd backend && INTEGRATION=1 go test -count=1 -v ./internal/integration -run '^TestAcceptance$$'
status:
	psql "$$DATABASE_URL" -f scripts/status.sql
stop:
	docker compose down
build:
	cd backend && go build ./...
verify:
	cd backend && go fmt ./... && go vet ./... && go test -count=1 ./... && go build ./...
	$(MAKE) integration race acceptance
phase1-up: up
	$(MAKE) migrate seed
phase1-test: test integration
phase1-smoke: acceptance

.PHONY: process-smoke
process-smoke:
	sh scripts/process-smoke.sh

.PHONY: policies phase2-acceptance
phase2-acceptance:
	cd backend && INTEGRATION=1 go test -count=1 -v ./internal/integration -run '^TestPhase2Acceptance$$'
.PHONY: phase2-traces
phase2-traces:
	cd backend && INTEGRATION=1 go test -count=1 -v ./internal/integration -run '^TestEngineering$$'
.PHONY: phase2-recovery phase2-integration
phase2-recovery:
	cd backend && INTEGRATION=1 go test -count=1 -v ./internal/integration -run 'Crashes|CrashWindows|DatabaseOutage|BlockedDeadline'
phase2-integration:
	cd backend && INTEGRATION=1 go test -count=1 -v ./internal/integration -run 'PolicyAPI|Migration001|RevisionAuthority|IndependentAlerts|Phase2Races|DeadlineGap|BlockedDeadline|LateFinalAndCoverage|CoverageRepair|WindowExemptions'

.PHONY: phase2-unit phase2-evaluate phase2-verify
phase2-unit:
	cd backend && go test -count=1 -v ./internal/engine
phase2-evaluate: phase2-unit phase2-traces phase2-acceptance
phase2-verify: verify
	$(MAKE) phase2-evaluate
.PHONY: phase2-demo
phase2-demo:
	sh scripts/phase2-demo.sh

.PHONY: phase3-test infer model real
phase3-test:
	cd backend && INTEGRATION=1 go test -count=1 -v ./internal/integration -run 'Fences|ContextFence|TimerBudget|Phase3Acceptance|InferenceCrashes|Phase3Stream|Phase3Capacity|Phase3Migration|Phase3Constraints|Phase3Fusion|Phase3Disconnect'
infer:
	cd backend && go run ./cmd/sentinel infer
model:
	.audioenv/bin/python -m uvicorn service:app --app-dir inference --host 127.0.0.1 --port 18082 --no-access-log
real:
	cd backend && INTEGRATION=1 REAL_NLI=1 go test -count=1 -timeout 5m -v ./internal/integration -run '^(TestEnabledModel|TestLocalModel)$$'

.PHONY: audio voice-install voice-fetch voice-check phase3-verify inspect-inference
audio:
	sh scripts/audio.sh
voice-install:
	python3.12 -m venv .audioenv
	.audioenv/bin/python -m pip install --only-binary=:all: -r inference/requirements.txt
voice-fetch:
	.audioenv/bin/python inference/download.py
	.audioenv/bin/python inference/download.py asr
voice-check:
	.audioenv/bin/ruff check inference
	.audioenv/bin/ruff format --check inference
	.audioenv/bin/python -m pytest -q inference
phase3-verify: voice-check
	sh scripts/native.sh make phase2-verify process-smoke phase2-demo phase3-test audio
	sh scripts/real.sh
inspect-inference:
	psql "$$DATABASE_URL" -c 'select state,failure,count(*) from jobs group by state,failure' -c 'select disposition,count(*) from outputs group by disposition'

.PHONY: profile31
profile31:
	cd backend && INTEGRATION=1 REAL_NLI=1 go test -count=5 -timeout 10m -v ./internal/integration -run '^TestEnabledModel$$'
.PHONY: review31
review31:
	cd backend && INTEGRATION=1 go test -count=1 -timeout 25m -v ./internal/integration -run '^TestLiveReview$$'
.PHONY: audio31 paced31
audio31:
	cd backend && INTEGRATION=1 go test -count=1 -v ./internal/integration -run '^TestRecognized31$$'
paced31:
	cd backend && INTEGRATION=1 PACED31=1 go test -count=1 -v ./internal/integration -run '^TestPaced31$$'
.PHONY: recovery31
recovery31:
	cd backend && INTEGRATION=1 go test -v -count=1 ./internal/integration -run 'TestServiceRecovery31|TestReviewTimeout31'

.PHONY: verify31 compare31
verify31:
	sh scripts/regression31.sh
	sh scripts/restart31.sh
	AUDIO31=local,sarvam2 sh scripts/native.sh make audio31
	$(MAKE) compare31
compare31:
	.audioenv/bin/python inference/report31.py prepare
	cd backend && COMPARE31=1 go test -count=1 -v ./internal/integration -run '^TestCompare31$$' >../docs/verification/p31/compare.txt
	.audioenv/bin/python inference/report31.py

.PHONY: burst32 rate32
burst32:
	cd backend && INTEGRATION=1 REAL_NLI=1 go test -count=2 -timeout 6m -v ./internal/integration -run '^TestEnabledModel$$'
rate32:
	cd backend && INTEGRATION=1 go test -count=1 -v ./internal/integration -run '^TestRate32$$'

.PHONY: audio32
audio32:
	sh scripts/continuous32.sh
.PHONY: repair32 quality32
repair32:
	cd backend && INTEGRATION=1 go test -race -count=1 -v ./internal/integration -run 'Deferred32|Reused32'
quality32:
	cd backend && QUALITY32=1 go test -count=1 -v ./internal/integration -run '^TestQuality32$$'

.PHONY: verify32
verify32:
	sh scripts/verify32.sh

.PHONY: profile4
profile4:
	sh scripts/profile4.sh $(TAG)
.PHONY: replay4
replay4:
	cd backend && INTEGRATION=1 go test -count=1 -v ./internal/integration -run 'Test(Replay4|ReplayLimit4|Earlier4|Legacy4|Threshold4|Deferred32|Fences|ContextFence)$$'
.PHONY: accept4
accept4:
	cd backend && INTEGRATION=1 go test -race -count=1 -v ./internal/integration -run '^TestAcceptance4$$'
.PHONY: scale4
scale4:
	cd backend && INTEGRATION=1 go test -timeout 12m -count=1 -v ./internal/integration -run '^TestScale4$$'
.PHONY: faults4
faults4:
	cd backend && INTEGRATION=1 FAULT4=1 go test -count=1 -v -timeout 4m ./internal/integration -run '^Test(Fault4|Operations4|Pressure4|Phase3Capacity|Phase3Stream|TimerBudget|ContextFence|Fences|DeadlineGap|Deferred32|ReviewTimeout31|ComplianceCrashes)$$'
.PHONY: verify4
verify4:
	sh scripts/verify4.sh
.PHONY: sql4
sql4:
	sh scripts/sql4.sh
.PHONY: timing4
timing4:
	cd backend && P4=1 INTEGRATION=1 go test -count=1 -v ./internal/integration -run '^TestTiming4$$'
.PHONY: dense4
dense4:
	cd backend && P4=1 INTEGRATION=1 go test -count=1 -v ./internal/integration -run '^TestDense4$$'
.PHONY: service4
service4:
	cd backend && SERVICE4=1 INTEGRATION=1 go test -v -count=1 ./internal/integration -run '^TestService4$$'

.PHONY: demo5 console5
demo5:
	cd frontend && npm run build
	sh scripts/native.sh make console5
console5:
	sh scripts/demo5.sh

.PHONY: verify5
verify5:
	sh scripts/verify5.sh
