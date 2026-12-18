package home

import (
	"encoding/json/v2"
	"errors"
)

// Read the explicit Assist permission from every supported ha-mcp format:
// legacy exposed_to.conversation, 9.x single entity_entry.options.conversation
// and 9.x mass exposed_entities.<id>.conversation. Missing permission, malformed
// data and mismatched entities fail closed.
func conversationExposure(raw []byte, id string) (bool, error) {
	var value struct {
		ExposedTo struct {
			Conversation *bool `json:"conversation"`
		} `json:"exposed_to"`
		EntityEntry *struct {
			ID      string `json:"entity_id"`
			Options struct {
				Conversation struct {
					ShouldExpose *bool `json:"should_expose"`
				} `json:"conversation"`
			} `json:"options"`
		} `json:"entity_entry"`
		ExposedEntities map[string]struct {
			Conversation *bool `json:"conversation"`
		} `json:"exposed_entities"`
	}
	if json.Unmarshal(raw, &value) != nil {
		return false, errors.New("invalid home exposure")
	}
	if value.ExposedTo.Conversation != nil {
		return *value.ExposedTo.Conversation, nil
	}
	if value.EntityEntry != nil {
		if value.EntityEntry.ID != id {
			return false, errors.New("home exposure entity mismatch")
		}
		permission := value.EntityEntry.Options.Conversation.ShouldExpose
		if permission == nil {
			return false, nil
		}
		return *permission, nil
	}
	if value.ExposedEntities != nil {
		entry, ok := value.ExposedEntities[id]
		if !ok || entry.Conversation == nil {
			return false, nil
		}
		return *entry.Conversation, nil
	}
	return false, nil
}
