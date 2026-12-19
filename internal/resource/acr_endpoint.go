package resource

import "os"

func acrEndpointOverride() string {
	return os.Getenv("AZ9S_ACR_ENDPOINT")
}
