//go:build ignore

package main

//go:generate go run scripts/fetch_spec/main.go

//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest -generate types,client -package v1 -o api/v1/client.gen.go spec/v1/openapi.json
