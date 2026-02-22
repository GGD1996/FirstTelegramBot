package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"
)

type BasicWordGenerator struct {
	adjectives []string
	nouns      []string
}

type Update struct {
	Message struct {
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		Text string `json:"text"`
	} `json:"message"`
}

type WordGenerator interface {
	Generate() string
}

func NewBasicWordGenerator(adjectives, nouns []string) *BasicWordGenerator {
	return &BasicWordGenerator{adjectives: adjectives, nouns: nouns}
}

func (g *BasicWordGenerator) Generate() string {
	adj := g.adjectives[rand.Intn(len(g.adjectives))]
	noun := g.nouns[rand.Intn(len(g.nouns))]
	return adj + " " + noun
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	var update Update
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		log.Printf("Error decoding update: %v", err)
		return
	}
	if update.Message.Text == "" {
		return
	}
	combination := generator.Generate()
	if err := sendMesssage(update.Message.Chat.ID, combination); err != nil {
		log.Printf("Error sending message: %v", err)
		return
	}
}

func sendMesssage(chatId int64, text string) error {
	botToken := os.Getenv("BOT_TOKEN")
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	payLoad := map[string]interface{}{
		"chat_id": chatId,
		"text":    text,
	}
	jsonData, err := json.Marshal(payLoad)
	if err != nil {
		return err
	}
	resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("we cant send message: %s", resp.Status)
	}
	return nil
}

var generator WordGenerator

func main() {
	rand.Seed(time.Now().UnixNano())
	adjectives := []string{"Быстрый", "Тонкий", "Высокий", "Органический"}
	nouns := []string{"лев", "заяц", "волк", "медведь"}
	generator = NewBasicWordGenerator(adjectives, nouns)
	http.HandleFunc("/", webhookHandler)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
