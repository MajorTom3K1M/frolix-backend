module github.com/amath/backend/pkg/redis

go 1.21

require (
	github.com/redis/go-redis/v9 v9.3.0
	github.com/amath/backend/pkg/config v0.0.0
	github.com/amath/backend/pkg/logger v0.0.0
)

replace github.com/amath/backend/pkg/config => ../config
replace github.com/amath/backend/pkg/logger => ../logger

require (
	github.com/cespare/xxhash/v2 v2.2.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
)