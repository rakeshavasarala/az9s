package model

type Account struct {
	CloudName     string            `json:"cloudName"`
	HomeTenantID  string            `json:"homeTenantId"`
	ID            string            `json:"id"`
	IsDefault     bool              `json:"isDefault"`
	Name          string            `json:"name"`
	State         string            `json:"state"`
	TenantID      string            `json:"tenantId"`
	TenantDomain  string            `json:"tenantDefaultDomain"`
	TenantDisplay string            `json:"tenantDisplayName"`
	User          AccountUser       `json:"user"`
	ManagedBy     []ManagedByTenant `json:"managedByTenants"`
}

type AccountUser struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type ManagedByTenant struct {
	TenantID string `json:"tenantId"`
}

type Subscription struct {
	ID             string            `json:"id"`
	SubscriptionID string            `json:"subscriptionId"`
	DisplayName    string            `json:"displayName"`
	State          string            `json:"state"`
	TenantID       string            `json:"tenantId"`
	ManagedBy      []ManagedByTenant `json:"managedByTenants"`
}

func (s Subscription) Via() string {
	if len(s.ManagedBy) > 0 {
		return "lighthouse"
	}
	return "direct"
}

type QueryResult struct {
	SkipToken       string           `json:"$skipToken"`
	Count           int64            `json:"count"`
	Data            []map[string]any `json:"data"`
	ResultTruncated any              `json:"resultTruncated"`
	TotalRecords    int64            `json:"totalRecords"`
}

type ActivityEvent struct {
	Caller            string         `json:"caller"`
	CorrelationID     string         `json:"correlationId"`
	EventDataID       string         `json:"eventDataId"`
	EventTimestamp    string         `json:"eventTimestamp"`
	ID                string         `json:"id"`
	OperationName     Localizable    `json:"operationName"`
	ResourceGroupName string         `json:"resourceGroupName"`
	ResourceID        string         `json:"resourceId"`
	Status            Localizable    `json:"status"`
	SubscriptionID    string         `json:"subscriptionId"`
	Raw               map[string]any `json:"-"`
}

type Localizable struct {
	LocalizedValue string `json:"localizedValue"`
	Value          string `json:"value"`
}

func (l Localizable) String() string {
	if l.LocalizedValue != "" {
		return l.LocalizedValue
	}
	return l.Value
}

type Cloud struct {
	Name           string
	ARMEndpoint    string
	PortalEndpoint string
}

func CloudByName(name string) Cloud {
	switch name {
	case "AzureChinaCloud":
		return Cloud{Name: name, ARMEndpoint: "https://management.chinacloudapi.cn", PortalEndpoint: "https://portal.azure.cn"}
	case "AzureUSGovernment":
		return Cloud{Name: name, ARMEndpoint: "https://management.usgovcloudapi.net", PortalEndpoint: "https://portal.azure.us"}
	default:
		return Cloud{Name: "AzureCloud", ARMEndpoint: "https://management.azure.com", PortalEndpoint: "https://portal.azure.com"}
	}
}
