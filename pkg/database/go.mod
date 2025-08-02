module github.com/amath/backend/pkg/database

go 1.21

require (
	github.com/jackc/pgx/v5 v5.5.0
	github.com/amath/backend/pkg/config v0.0.0
	github.com/amath/backend/pkg/logger v0.0.0
)

replace github.com/amath/backend/pkg/config => ../config
replace github.com/amath/backend/pkg/logger => ../logger

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20231201235250-de7065d80cb9 // indirect
	github.com/jackc/puddle/v2 v2.2.1 // indirect
	golang.org/x/crypto v0.15.0 // indirect
	golang.org/x/sync v0.5.0 // indirect
	golang.org/x/text v0.14.0 // indirect
)