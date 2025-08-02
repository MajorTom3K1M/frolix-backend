module github.com/amath/backend/pkg/jwt

go 1.21

require (
	github.com/golang-jwt/jwt/v5 v5.1.0
	github.com/amath/backend/pkg/config v0.0.0
	github.com/amath/backend/pkg/logger v0.0.0
)

replace github.com/amath/backend/pkg/config => ../config
replace github.com/amath/backend/pkg/logger => ../logger