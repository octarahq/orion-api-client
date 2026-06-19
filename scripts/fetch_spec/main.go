package main

import utils "github.com/octarahq/orion-api-client/utils/openapi"

func main() {
	utils.OpenAPIFetcher([]string{"https://api.orionhost.xyz/docs/openapi.json"}, []string{"v1"})
}
