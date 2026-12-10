package main

//go:generate go run ../../scripts/tools/get_tdjson.go

import (
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/ghostentity791-cell/gotdlib"
	"github.com/ghostentity791-cell/gotdlib/filters/message"
)

var (
	apiID   = int32(6)
	apiHash = ""
	tokens  = "ABC, DEF" // Comma-separated list of bot tokens to clone

	manager    *gotdlib.ClientManager
	tokenRegex = regexp.MustCompile(`\d{8,11}:[A-Za-z0-9_-]{35}`)
)

func main() {
	manager = gotdlib.NewClientManager("./libtdjson.so.1.8.72")

	splitTokens := strings.SplitSeq(tokens, ",")

	for token := range splitTokens {
		token = strings.TrimSpace(token)
		if token == "" || token == "ABC" || token == "DEF" {
			continue
		}
		config := gotdlib.DefaultClientConfig()
		config.DatabaseDirectory = "db_" + strings.Split(token, ":")[0]

		client, err := manager.RegisterClient(apiID, apiHash, token, config)
		if err != nil {
			log.Printf("Failed to add client for token %s: %v", token, err)
			continue
		}
		setupClient(client)
	}

	fmt.Println("Bots are running. Press Ctrl+C to stop.")
	manager.Idle()
}

func setupClient(c *gotdlib.Client) {
	c.OnUpdateNewMessage(func(client *gotdlib.Client, u *gotdlib.UpdateNewMessage) error {
		msg := u.Message
		origin := msg.ForwardInfo.Origin

		var senderID int64
		switch o := origin.(type) {
		case *gotdlib.MessageOriginUser:
			senderID = o.SenderUserId
		}

		if senderID == 93372553 {
			return cloneHandler(client, msg)
		}
		return nil
	}, gotdlib.MessageFilter(func(msg *gotdlib.Message) bool {
		return message.Private(msg) && msg.ForwardInfo != nil && msg.ForwardInfo.Origin != nil
	}).ForNewMessage())

	c.OnCommand("start", func(c *gotdlib.Client, msg *gotdlib.Message) error {
		_, err := msg.ReplyText(c, "Hello! I am a bot managed by ClientManager.", nil)
		return err
	})

	c.OnCommand("stop", func(c *gotdlib.Client, msg *gotdlib.Message) error {
		_, err := msg.ReplyText(c, "Stopping this bot...", nil)
		if err != nil {
			return err
		}
		go c.Close()
		return nil
	})

	c.OnCommand("stopall", func(c *gotdlib.Client, msg *gotdlib.Message) error {
		_, err := msg.ReplyText(c, "Stopping all bots...", nil)
		if err != nil {
			return err
		}
		go manager.Stop()
		return nil
	})

	c.OnMessage(func(c *gotdlib.Client, msg *gotdlib.Message) error {
		_, err := msg.Copy(c, msg.ChatId, &gotdlib.CopyMessageOpts{
			ReplyMarkup: msg.ReplyMarkup,
		})
		return err
	}, nil)
}

func cloneHandler(c *gotdlib.Client, msg *gotdlib.Message) error {
	text := msg.GetText()
	match := tokenRegex.FindString(text)
	if match == "" {
		_, _ = msg.ReplyText(c, "No valid bot token found in the forwarded message. Please forward a message that contains your bot token.", nil)
		return nil
	}
	botToken := match

	go func() {
		reply, err := msg.ReplyText(c, "Cloning "+match, nil)
		if err != nil {
			return
		}

		clientConfig := gotdlib.DefaultClientConfig()
		clientConfig.DatabaseDirectory = "db_" + strings.Split(botToken, ":")[0]

		newBot, err := manager.RegisterClient(apiID, apiHash, botToken, clientConfig)
		if err != nil {
			log.Printf("Failed to register new bot: %v", err)
			_, _ = msg.EditText(c, "Failed to register your bot. Is the token valid?", nil)
			return
		}
		setupClient(newBot)

		me := newBot.Me()
		_, _ = reply.EditText(c, me.FirstName+" has been successfully started", nil)
	}()

	return nil
}
