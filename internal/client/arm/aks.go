package arm

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

func (a *API) AKSPower(ctx context.Context, id, action string) error {
	path := strings.TrimRight(ResourcePath(id), "/") + "/" + action + "?api-version=" + ContainerServiceAPIVersion
	_, hdr, err := a.c.PostWrite(ctx, path)
	if err != nil {
		return err
	}
	return a.c.PollAsync(ctx, hdr)
}

func (a *API) AKSCluster(ctx context.Context, id string) (map[string]any, error) {
	path := strings.TrimRight(ResourcePath(id), "/") + "?api-version=" + ContainerServiceAPIVersion
	raw, _, err := a.c.Get(ctx, path)
	if err != nil {
		return nil, err
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}
	return obj, nil
}

func (a *API) AKSUserKubeconfig(ctx context.Context, id string) ([]byte, error) {
	path := strings.TrimRight(ResourcePath(id), "/") + "/listClusterUserCredential?api-version=" + ContainerServiceAPIVersion + "&format=exec"
	raw, _, err := a.c.PostJSON(ctx, path, map[string]any{})
	if err != nil {
		return nil, err
	}
	var result struct {
		Kubeconfigs []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"kubeconfigs"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	if len(result.Kubeconfigs) == 0 {
		return nil, fmt.Errorf("no kubeconfig returned")
	}
	decoded, err := base64.StdEncoding.DecodeString(result.Kubeconfigs[0].Value)
	if err != nil {
		return nil, err
	}
	return decoded, nil
}

func ClusterPower(obj map[string]any) string {
	props, _ := obj["properties"].(map[string]any)
	ps, _ := props["powerState"].(map[string]any)
	if code, _ := ps["code"].(string); code != "" {
		return code
	}
	return ""
}
