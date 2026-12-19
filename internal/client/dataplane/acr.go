package dataplane

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/rakeshavasarala/az9s/internal/client"
	"github.com/rakeshavasarala/az9s/internal/client/arm"
)

const ACRScope = "https://containerregistry.azure.net/.default"

type ACR struct {
	c        *client.Client
	endpoint string
}

func NewACR(c *client.Client, loginServer string) *ACR {
	endpoint := loginServer
	if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
		endpoint = "https://" + endpoint
	}
	return &ACR{c: c, endpoint: strings.TrimRight(endpoint, "/")}
}

func (a *ACR) Repositories(ctx context.Context) ([]string, error) {
	raw, _, err := a.c.GetAbsolute(ctx, a.endpoint+"/acr/v1/_catalog?api-version="+arm.ACRDataPlaneAPIVersion, ACRScope)
	if err != nil {
		return nil, err
	}
	var body struct {
		Repositories []string `json:"repositories"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	return body.Repositories, nil
}

type Tag struct {
	Name           string `json:"name"`
	Digest         string `json:"digest"`
	CreatedTime    string `json:"createdTime"`
	LastUpdateTime string `json:"lastUpdateTime"`
	Size           int64  `json:"-"`
}

type Manifest struct {
	Digest    string   `json:"digest"`
	ImageSize int64    `json:"imageSize"`
	Tags      []string `json:"tags"`
}

func (a *ACR) Tags(ctx context.Context, repo string) ([]Tag, error) {
	raw, _, err := a.c.GetAbsolute(ctx, fmt.Sprintf("%s/acr/v1/%s/_tags?api-version=%s", a.endpoint, repo, arm.ACRDataPlaneAPIVersion), ACRScope)
	if err != nil {
		return nil, err
	}
	var body struct {
		Tags []Tag `json:"tags"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	sizes, _ := a.manifestSizes(ctx, repo)
	for i := range body.Tags {
		body.Tags[i].Size = sizes[body.Tags[i].Digest]
	}
	return body.Tags, nil
}

func (a *ACR) manifestSizes(ctx context.Context, repo string) (map[string]int64, error) {
	raw, _, err := a.c.GetAbsolute(ctx, fmt.Sprintf("%s/acr/v1/%s/_manifests?api-version=%s", a.endpoint, repo, arm.ACRDataPlaneAPIVersion), ACRScope)
	if err != nil {
		return nil, err
	}
	var body struct {
		Manifests []Manifest `json:"manifests"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	out := map[string]int64{}
	for _, m := range body.Manifests {
		out[m.Digest] = m.ImageSize
	}
	return out, nil
}

func LighthouseMessage(homeTenant string) string {
	return fmt.Sprintf("Lighthouse gives control-plane access only; run `az login --tenant %s` to see this", homeTenant)
}

func IsAuthError(err error) bool {
	var api *client.APIError
	if client.AsAPIError(err, &api) {
		return api.Status == http.StatusUnauthorized || api.Status == http.StatusForbidden
	}
	return false
}
