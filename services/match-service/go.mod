module github.com/amath/backend/services/match-service

go 1.21

require (
	github.com/amath/backend/api/proto/match v0.0.0
	github.com/amath/backend/pkg/config v0.0.0
	github.com/amath/backend/pkg/logger v0.0.0
	github.com/amath/backend/pkg/redis v0.0.0
	github.com/google/uuid v1.4.0
	google.golang.org/grpc v1.59.0
	google.golang.org/protobuf v1.31.0
)

replace github.com/amath/backend/api/proto/match => ../../api/proto/match
replace github.com/amath/backend/pkg/config => ../../pkg/config
replace github.com/amath/backend/pkg/logger => ../../pkg/logger
replace github.com/amath/backend/pkg/redis => ../../pkg/redis