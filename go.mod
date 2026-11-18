module github.com/e2engine/cli

go 1.27

require (
	github.com/e2engine/core v0.3.1
	github.com/e2engine/repository v0.3.1
	github.com/e2engine/runner-local v0.3.0
	github.com/e2engine/telemetry-go v0.0.0-00010101000000-000000000000
	github.com/spf13/cobra v1.10.2
	github.com/ygrebnov/config v0.5.0
	github.com/ygrebnov/errorc v0.6.1
	github.com/ygrebnov/keys v0.2.0
	github.com/ygrebnov/log v0.5.1
	github.com/ygrebnov/model v0.8.1
	github.com/ygrebnov/render v0.0.1
	go.uber.org/mock v0.6.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/bufbuild/protocompile v0.14.1 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/e2engine/instrumentation-go v0.2.3 // indirect
	github.com/e2engine/instrumentation-go/grpc v0.2.1 // indirect
	github.com/e2engine/instrumentation-go/http v0.2.2 // indirect
	github.com/golang-migrate/migrate/v4 v4.20.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	github.com/ygrebnov/metrics v0.1.1 // indirect
	github.com/ygrebnov/workers v0.7.1 // indirect
	golang.org/x/net v0.62.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261110000943-09e21b237f2c // indirect
	google.golang.org/grpc v1.85.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.62.0 // indirect
)

replace github.com/e2engine/telemetry-go => ../telemetry-go
