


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
	resp, err := http.PostForm(api, data)
	if err != nil {
		log.Println(err)
		return
	}
	defer resp.Body.Close()

}

func getUpdates(token string, offset int) ([]Update, error) {

	api := fmt.Sprintf(
		"https://api.telegram.org/bot%s/getUpdates?timeout=30&offset=%d",
		token, offset,
	)
	client := &http.Client{Timeout: 40 * time.Second}
	resp, err := client.Get(api)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result struct {
		OK bool `json:"ok"`
		Results []Update `json:"result"`
	}
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return nil, err
	}
	return result.Results, nil

}

func main() {

	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is missing")
	}
	log.Println("Mines Signals Bot started")
	offset := 0
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for {
		updates, err := getUpdates(token, offset)
		if err != nil {
			log.Println("Telegram error:", err)
			time.Sleep(3 * time.Second)
			continue
		}
		for _, update := range updates {
			offset = update.UpdateID + 1
			if update.Message == nil {
				continue
			}
			chatID := update.Message.Chat.ID
			msg := strings.TrimSpace(update.Message.Text)
			switch msg {
			case "/start":
				sendMessage(token, chatID,
					"💎 Welcome to Mines Signals!\n\nBoard: 5x5\nMines: 5\n\nType /signal for 5 random tile suggestions.")
			case "/signal":
				tiles := rng.Perm(25)[:5]
				var output strings.Builder
				output.WriteString("💎 Your 5 Random Mines Suggestions\n\n")
				for i, tile := range tiles {
					fmt.Fprintf(&output, "Tile %d: %d\n", i+1, tile+1)
				}
				output.WriteString("\n⚠️ These are random suggestions, not guaranteed safe tiles.")
				sendMessage(token, chatID, output.String())
			default:
				sendMessage(token, chatID,
					"Type /start to begin or /signal for random suggestions.")
			}
		}
	}

}
