module github.com/amath/backend/pkg/logger

go 1.21

require (
	go.uber.org/zap v1.26.0
	github.com/amath/backend/pkg/config v0.0.0
)

replace github.com/amath/backend/pkg/config => ../config

require (
	go.uber.org/multierr v1.10.0 // indirect
)