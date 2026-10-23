package util

import (
	"github.com/google/uuid"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

// FilterModulesBySubscription returns only the modules that are present in the subscribed items
func FilterModulesBySubscription(allModules []db.Module, items []db.SubscribedItem) []db.Module {
	itemMap := make(map[uuid.UUID]bool)
	for _, item := range items {
		itemMap[item.ModuleID] = true
	}

	filtered := make([]db.Module, 0)
	for _, m := range allModules {
		if m.IsActive != nil && *m.IsActive && itemMap[m.ID] {
			filtered = append(filtered, m)
		}
	}
	return filtered
}
