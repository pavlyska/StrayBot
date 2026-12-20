package game

import d "github.com/bwmarrin/discordgo"

const OwnerID = "750218188922290257"

func GrantLimit(kind string) int64 {
	switch kind {
	case "1":
		return 1_000_000
	case "3", "4":
		return 1_000_000_000_000
	}
	return 0
}

func quantityModal(t Text, id string) *d.InteractionResponse {
	required := true
	return &d.InteractionResponse{Type: d.InteractionResponseModal, Data: &d.InteractionResponseData{
		CustomID: "amount:" + id, Title: t["ui.quantity"], Components: []d.MessageComponent{d.Label{
			Label: t["field.quantity"], Description: t["grantLimits"], Component: d.TextInput{Style: d.TextInputShort, CustomID: "fish", Placeholder: "100", Required: &required, MinLength: 1, MaxLength: 13},
		}},
	}}
}
