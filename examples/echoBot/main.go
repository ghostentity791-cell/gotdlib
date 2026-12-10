package main

//go:generate go run ../../scripts/tools/get_tdjson.go

import (
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/ghostentity791-cell/gotdlib"
	"github.com/ghostentity791-cell/gotdlib/filters/message"
)

func main() {
	apiID := int32(6)
	apiHash := ""
	botToken := ""

	bot, err := gotdlib.NewClient(apiID, apiHash, botToken, nil)
	if err != nil {
		panic(err)
	}

	var startTime = time.Now()

	bot.OnCommand("start", func(c *gotdlib.Client, u *gotdlib.Message) error {
		kb := &gotdlib.ReplyMarkupInlineKeyboard{
			Rows: [][]gotdlib.InlineKeyboardButton{
				{
					{
						Text: "GoTDLib GitHub",
						Type: &gotdlib.InlineKeyboardButtonTypeUrl{
							Url: "https://github.com/ghostentity791-cell/gotdlib",
						},
					},
				},
			},
		}

		opts := &gotdlib.SendMessageOpts{
			ReplyTo: &gotdlib.InputMessageReplyToMessage{
				MessageId: u.Id,
			},
			ReplyMarkup: kb,
		}

		_, err := c.SendMessage(u.ChatId, "Hello! I am an echo bot powered by gotdlib "+gotdlib.Version, opts)
		if err != nil {
			log.Printf("Error sending message: %v", err)
		}
		return nil
	})

	bot.OnUpdateDeleteMessages(func(c *gotdlib.Client, u *gotdlib.UpdateDeleteMessages) error {
		log.Printf("Messages deleted: %v (ChatID %d)", u.MessageIds, u.ChatId)
		return nil
	}, nil)

	bot.OnCommand("go", func(c *gotdlib.Client, u *gotdlib.Message) error {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)

		uptime := time.Since(startTime).Round(time.Second)
		reply := fmt.Sprintf(
			"Go runtime stats\n\n"+
				"• Goroutines : %d\n"+
				"• CPUs       : %d\n"+
				"• GOMAXPROCS : %d\n"+
				"• Uptime     : %s\n\n"+
				"Memory\n"+
				"• Alloc      : %.2f MB\n"+
				"• HeapAlloc  : %.2f MB\n"+
				"• Sys        : %.2f MB\n"+
				"• GC cycles  : %d",
			runtime.NumGoroutine(),
			runtime.NumCPU(),
			runtime.GOMAXPROCS(0),
			uptime,
			float64(m.Alloc)/1024/1024,
			float64(m.HeapAlloc)/1024/1024,
			float64(m.Sys)/1024/1024,
			m.NumGC,
		)

		_, err := c.SendMessage(u.ChatId, reply, &gotdlib.SendMessageOpts{ReplyToMessageID: u.Id})
		return err
	})

	// Example using a filter to only echo private messages
	bot.OnMessage(func(c *gotdlib.Client, u *gotdlib.Message) error {
		_, err := c.ForwardMessages(u.ChatId, u.ChatId, []int64{u.Id}, &gotdlib.ForwardMessagesOpts{SendCopy: true})
		return err
	}, message.Private)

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
