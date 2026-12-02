.PHONY: run run-nacos test fmt loadtest build

LOCAL_CONFIG ?= ./.config-local.ini

run:
	go run . server -e false -r $(LOCAL_CONFIG)

run-nacos:
	go run . server -e true -s $${NACOS_SERVER} -n $${NACOS_NAMESPACE} -r ./nacos

test:
	go test ./...

fmt:
	gofmt -w cmd internal

loadtest:
	go run ./cmd/loadtest -n 200 -c 50

build:
	go build -o ./ai_demo .
