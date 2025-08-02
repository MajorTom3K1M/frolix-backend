module github.com/amath/backend/services/user-service

go 1.21

require (
	github.com/amath/backend/api/proto/user v0.0.0
	github.com/amath/backend/pkg/config v0.0.0
	github.com/amath/backend/pkg/database v0.0.0
	github.com/amath/backend/pkg/logger v0.0.0
	github.com/amath/backend/pkg/jwt v0.0.0
	github.com/google/uuid v1.4.0
	golang.org/x/crypto v0.15.0
	google.golang.org/grpc v1.59.0
	google.golang.org/protobuf v1.31.0
)

replace github.com/amath/backend/api/proto/user => ../../api/proto/user
replace github.com/amath/backend/pkg/config => ../../pkg/config
replace github.com/amath/backend/pkg/database => ../../pkg/database
replace github.com/amath/backend/pkg/logger => ../../pkg/logger
replace github.com/amath/backend/pkg/jwt => ../../pkg/jwt

require (
	github.com/golang/protobuf v1.5.3 // indirect
	golang.org/x/net v0.18.0 // indirect
	golang.org/x/sys v0.14.0 // indirect
	golang.org/x/text v0.14.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20231106174013-bbf56f31fb17 // indirect
)