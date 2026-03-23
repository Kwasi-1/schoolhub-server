package util

import (
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

// FilterModulesBySubscription returns only the modules that are present in the subscription items
func FilterModulesBySubscription(modules []db.SchoolModule, items []db.SubscriptionItem) []db.SchoolModule {
	itemMap := make(map[string]bool)
	for _, item := range items {
		itemMap[item.ItemName] = true
	}

	filtered := make([]db.SchoolModule, 0)
	for _, m := range modules {
		if m.IsEnabled != nil && *m.IsEnabled && itemMap[m.ModuleName] {
			filtered = append(filtered, m)
		}
	}
	return filtered
}
