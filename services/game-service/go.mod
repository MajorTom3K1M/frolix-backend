module github.com/amath/backend/services/game-service

go 1.21

require (
	github.com/amath/backend/api/proto/game v0.0.0
	github.com/amath/backend/pkg/config v0.0.0
	github.com/amath/backend/pkg/database v0.0.0
	github.com/amath/backend/pkg/logger v0.0.0
	github.com/amath/backend/pkg/redis v0.0.0
	github.com/google/uuid v1.4.0
	google.golang.org/grpc v1.59.0
	google.golang.org/protobuf v1.31.0
)

replace github.com/amath/backend/api/proto/game => ../../api/proto/game
replace github.com/amath/backend/pkg/config => ../../pkg/config
replace github.com/amath/backend/pkg/database => ../../pkg/database
replace github.com/amath/backend/pkg/logger => ../../pkg/logger
replace github.com/amath/backend/pkg/redis => ../../pkg/redis