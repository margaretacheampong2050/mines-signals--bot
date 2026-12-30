

package main

import (

	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

)

type Update struct {

	UpdateID int `json:"update_id"`
	Message *Message `json:"message"`

}

type Message struct {

	Text string `json:"text"`
	Chat struct {
		ID int64 `json:"id"`
	} `json:"chat"`

}

func sendMessage(token string, chatID int64, text string) {

	api := "https://api.telegram.org/bot" + token + "/sendMessage"
	data := url.Values{}
	data.Set("chat_id", fmt.Sprint(chatID))
	data.Set("text", text)
	_, err := http.PostForm(api, data)
	if err != nil {
		log.Println(err)
	}

}

func main() {

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("Missing TELEGRAM_BOT_TOKEN")
	}
	rand.Seed(time.Now().UnixNano())
	offset := 0
	for {
		api := fmt.Sprintf(
			"https://api.telegram.org/bot%s/getUpdates?timeout=30&offset=%d",
			token, offset,
		)
		resp, err := http.Get(api)
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}
		var result struct {
			OK bool `json:"ok"`
			Results []Update `json:"result"`
		}
		err = json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}
		for _, update := range result.Results {
			offset = update.UpdateID + 1
			if update.Message == nil {
				continue
			}
			msg := strings.TrimSpace(update.Message.Text)
			chatID := update.Message.Chat.ID
			switch msg {
			case "/start":
				sendMessage(token, chatID,
					"Welcome to Mines Signals! 💎\n\n"+
						"Board: 5x5\nMines: 5\n\n"+
						"Type /signal for 5 random tile suggestions.")
			case "/signal":
				tiles := rand.Perm(25)[:5]
				var output strings.Builder
				output.WriteString("💎 Random Mines suggestions\n\n")
				for _, tile := range tiles {
					fmt.Fprintf(&output, "Tile %d\n", tile+1)
				}
				output.WriteString("\nThese are random guesses, not guaranteed safe tiles.")
				sendMessage(token, chatID, output.String())
			default:
				sendMessage(token, chatID, "Type /start or /signal")
			}
		}
	}

}
