package app

import (
	"fmt"
	"strings"

	"github.com/rakeshavasarala/az9s/internal/model"
)

func PortalURL(cloud model.Cloud, tenantID, resourceID string) string {
	portal := strings.TrimRight(cloud.PortalEndpoint, "/")
	id := resourceID
	if !strings.HasPrefix(id, "/") {
		id = "/" + id
	}
	if tenantID == "" {
		return fmt.Sprintf("%s/#resource%s", portal, id)
	}
	return fmt.Sprintf("%s/#@%s/resource%s", portal, tenantID, id)
}

func SubscriptionPortalID(subID string) string {
	if strings.HasPrefix(subID, "/subscriptions/") {
		return subID
	}
	return "/subscriptions/" + subID
}

func ResourceGroupPortalID(subID, rg string) string {
	return SubscriptionPortalID(subID) + "/resourceGroups/" + rg
}
