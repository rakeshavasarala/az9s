package auth

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"

	"github.com/rakeshavasarala/az9s/internal/model"
)

func AZAvailable() bool {
	_, err := exec.LookPath("az")
	return err == nil
}

func AZVersion() string {
	out, err := exec.Command("az", "version", "--output", "json").Output()
	if err != nil {
		return ""
	}
	var parsed struct {
		CLI string `json:"azure-cli"`
	}
	if json.Unmarshal(out, &parsed) == nil && parsed.CLI != "" {
		return parsed.CLI
	}
	return strings.TrimSpace(string(out))
}

func ListAccounts() ([]model.Account, error) {
	out, err := exec.Command("az", "account", "list", "--output", "json").Output()
	if err != nil {
		return nil, err
	}
	var accounts []model.Account
	if err := json.Unmarshal(out, &accounts); err != nil {
		return nil, err
	}
	return accounts, nil
}

func CurrentAccount() (model.Account, error) {
	out, err := exec.Command("az", "account", "show", "--output", "json").Output()
	if err != nil {
		return model.Account{}, err
	}
	var account model.Account
	if err := json.Unmarshal(out, &account); err != nil {
		return model.Account{}, err
	}
	return account, nil
}

func EnvReady() bool {
	return os.Getenv("AZURE_TENANT_ID") != "" && os.Getenv("AZURE_CLIENT_ID") != "" && os.Getenv("AZURE_CLIENT_SECRET") != ""
}
