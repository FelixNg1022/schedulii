# ENV can be empty or 'test'
-include .env
-include .env.$(ENV)
export

BINARY_NAME=../bin/schedulii
BACKEND_DIR=./backend/src
FRONTEND_DIR=./frontend

# --- BUILD COMMANDS ---

build_and_run: build run

build_and_run_dev: dependencies_setup build run

build: build_frontend build_backend

build_frontend:
	cd ${FRONTEND_DIR} && \
	npm run build

build_run_backend: dependencies_setup build_backend run

build_backend:
	cd ${BACKEND_DIR} && \
	go build -o ${BINARY_NAME} main.go wire_gen.go app.go

run:
	cd ${BACKEND_DIR} && \
	./${BINARY_NAME}

clean: 
	cd ${BACKEND_DIR} && \
	rm ${BINARY_NAME}

# --- CONTINUOUS INTEGRATION ---

ci: ci_frontend ci_backend

ci_frontend: lint_frontend test_unit_frontend

# Requires ENV=test when calling make
ci_backend: lint_backend test_unit_backend test_integration

# --- STATIC CODE ANALYSIS ---

lint_fix_frontend:
	cd ${FRONTEND_DIR} && \
	npm run lint-fix && \
	cd ..

lint_fix_backend:
	cd ${BACKEND_DIR} && \
	printf "Running gofmt on backend code... \n" && \
    gofmt -s -l -w . && \
    cd ..

lint_frontend:
	cd ${FRONTEND_DIR} && \
	npm run lint && \
	cd ..

lint_backend:
	cd ${BACKEND_DIR} && \
	golangci-lint run --enable gofmt && \
	go vet ./... && \
	cd ..

# --- TESTING ---

test_unit_frontend:
	cd ${FRONTEND_DIR} && \
	npm run test -- --watchAll=false && \
	cd ..

test_unit_backend:
	cd ${BACKEND_DIR} && \
	go test -v ./... && \
	cd ..

test_integration_backend:
	cd ${BACKEND_DIR} && \
	go test -v -tags=integration ./... && \
	cd ..

test_integration: dependencies_setup test_integration_backend dependencies_teardown

dependencies_setup:
	docker compose up -d

dependencies_teardown:
	docker compose down --volumes --remove-orphans

# When running make commands for testing, set flag to ENV=test
# Currently unused since the default environment is development. Will be used once we deploy to prod.
test_only:
# A .env.test file mut exist with configs for testing
ifeq (,$(wildcard .env.test))
	$(error .env.test file must exist)
endif
# Check that ENV=test when running makefile
ifneq ($(ENV),test)
	$(error ENV must be test)
endif
