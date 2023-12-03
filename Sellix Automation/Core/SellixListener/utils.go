package sellix

import (
	log "Sellix/Core/Log"
	types "Sellix/Core/Types"
	"strconv"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/webhook"
)

var (
	SuccessMessagePublic = `
	
	**Successfully Checked Sellix Order**

	**Product Title**: %s
	**Product ID**: %s

	**Invoice ID**: %s
	**Time Taken**: %v
	**Date Checked**: %v

	**Valid**: %d
	**Invalid**: %d
	`

	SuccessMessagePrivate = `
	
	**Successfully Checked Sellix Order**

	**Product Title**: %s
	**Product ID**: %s

	**Invoice ID**: %s
	**Time Taken**: %v
	**Date Checked**: %v

	**Valid**: %d
	**Invalid**: %d

	**Valid**
	` + "```" + `
	%s
	` + "```" + `

	**Invalid**
	` + "```" + `
	%s
	` + "```" + `
	`
)

func SendWebhook(message string) {
	client, err := webhook.NewWithURL(types.Cfg.Webhook)

	if err != nil {
		log.LogError(log.GetStackTrace(), "Could not send webhook message, Error: %v", err)
		return
	}

	embed := discord.NewEmbedBuilder().
		SetTitle("New Sellix Sale").
		SetColor(func() int {
			converted, err := strconv.ParseInt(types.Cfg.Webhook, 16, 0)

			if err != nil {
				log.LogError(log.GetStackTrace(), "Could not convert hex into integer, Error: %v", err)
				return 000000
			}

			return int(converted)
		}()).
		SetAuthorName("Spotium").
		SetDescription(message).
		Build()

	_, err = client.CreateEmbeds([]discord.Embed{embed})

	if err != nil {
		log.LogError(log.GetStackTrace(), "Could not send webhook message, Error: %v", err)
		return
	}
}
