module github.com/tousart/factory_analyst/test_producer

go 1.27.2

require (
	github.com/tousart/factory_analyst v0.0.0
	github.com/twmb/franz-go v1.22.4
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/pierrec/lz4/v4 v4.1.34 // indirect
	github.com/twmb/franz-go/pkg/kmsg v1.15.2 // indirect
)

// Сгенерированный код контракта sensors берётся из сервиса.
replace github.com/tousart/factory_analyst => ../backend
