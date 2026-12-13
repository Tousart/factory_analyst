BACKEND := $(CURDIR)/backend

PROTO_SRC := api
PROTO_OUT := pkg/api
PROTO_FILES := $(shell cd $(BACKEND) && find $(PROTO_SRC) -name '*.proto')

LOCAL_BIN := $(BACKEND)/bin
VENDOR_PROTO := $(BACKEND)/vendor.protogen

PROTOC_GEN_GO_VERSION := v1.36.11
PROTOC_GEN_GO_GRPC_VERSION := v1.6.2
PROTOC_GEN_GRPC_GATEWAY_VERSION := v2.31.0
GOOGLEAPIS_COMMIT := b29d17037e889281b718bfffdeea534aed00d36f
GOOGLEAPIS_URL := https://raw.githubusercontent.com/googleapis/googleapis/$(GOOGLEAPIS_COMMIT)

.PHONY: check build run fakerun stop clean seed psql test generate proto-deps

# Проверить, что сервис собирается: собрать бинарник в каталоге пакета и сразу удалить его.
# go clean удаляет бинарник, собранный go build (factory_analyst или factory_analyst.exe),
# поэтому команда не зависит от ОС и не требует /dev/null.
check:
	cd $(BACKEND)/cmd/factory_analyst && go build && go clean

build:
	docker compose --profile test build

run:
	docker compose up --build

# Поднять стенд вместе с тестовым продюсером test-producer (профиль test, localhost:8090).
fakerun:
	docker compose --profile test up --build

# Остановить и удалить контейнеры. Образы и данные БД (том) остаются.
stop:
	docker compose --profile test down

# Удалить всё: контейнеры, все образы проекта (в том числе postgres и migrate) и тома с данными БД.
clean:
	docker compose --profile test down --rmi all --volumes --remove-orphans

# Заполнить справочники тестовыми данными из test_data (контейнеры должны быть запущены, `make run`)
# и перечитать кэш справочников сервиса. Обе команды выполняются внутри контейнеров (Linux),
# поэтому вывод там можно отбросить в /dev/null, а на хосте не нужны ни /dev/null, ни curl.
seed:
	docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -q -o /dev/null -U user -d factory_analyst < test_data/reference.sql
	docker compose exec -T analyst-service wget -q -O /dev/null --post-data= http://localhost:8082/admin/reload

# Открыть psql к БД сервиса в контейнере postgres (контейнеры должны быть запущены, `make run`).
psql:
	docker compose exec postgres psql -U user -d factory_analyst

# Зависимости для grpc.
proto-deps:
	cd $(BACKEND) && GOBIN=$(LOCAL_BIN) go install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)
	cd $(BACKEND) && GOBIN=$(LOCAL_BIN) go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@$(PROTOC_GEN_GO_GRPC_VERSION)
	cd $(BACKEND) && GOBIN=$(LOCAL_BIN) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@$(PROTOC_GEN_GRPC_GATEWAY_VERSION)
	mkdir -p $(VENDOR_PROTO)/google/api
	curl -sSfL -o $(VENDOR_PROTO)/google/api/annotations.proto $(GOOGLEAPIS_URL)/google/api/annotations.proto
	curl -sSfL -o $(VENDOR_PROTO)/google/api/http.proto $(GOOGLEAPIS_URL)/google/api/http.proto

# Сгенерировать прото файлы.
generate:
	cd $(BACKEND) && rm -rf $(PROTO_OUT) && mkdir -p $(PROTO_OUT)
	cd $(BACKEND) && PATH=$(LOCAL_BIN):$$PATH protoc -I $(PROTO_SRC) -I $(VENDOR_PROTO) \
		--go_out=$(PROTO_OUT) --go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_OUT) --go-grpc_opt=paths=source_relative \
		--grpc-gateway_out=$(PROTO_OUT) --grpc-gateway_opt=paths=source_relative \
		$(PROTO_FILES)
