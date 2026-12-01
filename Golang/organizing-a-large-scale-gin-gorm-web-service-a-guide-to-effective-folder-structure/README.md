# Organising the folders of a large Gin and GORM web service

Code for the fenixara.com tutorial: https://fenixara.com/organizing-a-large-scale-gin-gorm-web-service-a-guide-to-effective-folder-structure/

# Folder structure for a Gin + GORM service (runnable code)

The service itself lives in ../building-modern-web-services-with-golang-gin-and-gorm-a-practical-guide
(module example.com/shop). Both posts use that one service.

This folder only has `outside/`, a second module that tries to import `example.com/shop/internal/config`.
It fails on purpose, to show that the go tool blocks imports of `internal` packages from other modules:

```bash
cd outside && go run .
# package example.com/outside
#	main.go:8:2: use of internal package example.com/shop/internal/config not allowed
```

Commands used in the post, run in the shop folder:

```bash
find . -name '*.go' | sort
go test ./...
go test ./internal/dtos -v
go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./internal/...
```
