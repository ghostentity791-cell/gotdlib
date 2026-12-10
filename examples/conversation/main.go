package main

//go:generate go run ../../scripts/tools/get_tdjson.go

import (
	"log"

	"github.com/ghostentity791-cell/gotdlib"
)

func main() {
	apiID := int32(6)
	apiHash := ""
	botToken := ""

	bot, err := gotdlib.NewClient(apiID, apiHash, botToken, nil)
	if err != nil {
		panic(err)
	}

	bot.OnCommand("start", func(c *gotdlib.Client, u *gotdlib.Message) error {
		_, err := c.SendMessage(u.ChatId, "Hello! I am a conversation bot powered by gotdlib "+gotdlib.Version+". What's your name?", &gotdlib.SendMessageOpts{ReplyToMessageID: u.Id})
		if err != nil {
			log.Printf("Error sending message: %v", err)
			return err
		}

		res, err := c.Ask(u.ChatId, &gotdlib.WaitMessageOpts{
			Filter: func(m *gotdlib.Message) bool {
				_, ok := m.SenderId.(*gotdlib.MessageSenderUser)
				return ok
			},
		})

		if err != nil {
			log.Printf("Error asking: %v", err)
			return err
		}

		text := res.GetText()
		_, err = c.SendMessage(u.ChatId, "Hello "+text+"!", &gotdlib.SendMessageOpts{ReplyToMessageID: res.Id})
		return err
	})

	err = bot.Start()
	if err != nil {
		log.Fatalf("Failed to start bot: %v", err)
	}

	me := bot.Me()
	username := ""
	if me.Usernames != nil && len(me.Usernames.ActiveUsernames) > 0 {
		username = me.Usernames.ActiveUsernames[0]
	}
	bot.Logger.Info("Logged in", "username", username, "id", me.Id)
	bot.Idle()
}
