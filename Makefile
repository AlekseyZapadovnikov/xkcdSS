container_runtime := $(shell which podman || which docker)

COVER_DIR := tests/coverage
COVER_RAW := $(COVER_DIR)/cover.raw.out
COVER_OUT := $(COVER_DIR)/cover.out

$(info using ${container_runtime})

up: down
	${container_runtime} compose up --build -d

down:
	${container_runtime} compose down

clean:
	${container_runtime} compose down -v

run-tests:
	${container_runtime} run --rm --network=host tests:latest

test:
	make clean
	make up
	@echo wait cluster to start && sleep 10
	make run-tests
	make clean
	@echo "test finished"

lint:
	make -C search-services lint

proto:
	make -C search-services protobuf


cover:
	mkdir -p $(COVER_DIR)
	go test \
		./search-services/api/... \
		./search-services/update/... \
		./search-services/search/... \
		./search-services/words/... \
		-coverprofile=$(COVER_RAW) -count=1
	sed -e 's#yadro.com/course/api/#./search-services/api/#' \
	    -e 's#yadro.com/course/update/#./search-services/update/#' \
	    -e 's#yadro.com/course/search/#./search-services/search/#' \
	    -e 's#yadro.com/course/words/#./search-services/words/#' \
	    $(COVER_RAW) > $(COVER_OUT)
	go-test-coverage --config ./.testcoverage.yml
	go tool cover -html=$(COVER_OUT) -o cover.html

tools:
	go install github.com/yoheimuta/protolint/cmd/protolint@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $$(go env GOPATH)/bin v2.4.0
	@echo "checking protobuf compiler, if it fails follow guide at https://protobuf.dev/installation/"
	@which -s protoc && echo OK || exit 1