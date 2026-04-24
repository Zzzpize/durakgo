package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"durakonline"
)

func main() {
	c, err := durakonline.NewClient(durakonline.Config{})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Shutdown()

	if _, err := c.Authorization.SigninByAccessToken("access_token"); err != nil {
		log.Fatal(err)
	}

	c.On("user_msg", func(msg map[string]interface{}) {
		fromID := int(msg["from"].(float64))
		toID := int(msg["to"].(float64))
		name, _ := msg["name"].(string)
		replyTo := fromID
		if toID != c.UID {
			replyTo = toID
		}
		go func() {
			_, err := c.Friend.SendMessage(fmt.Sprintf(">>%s, hello!", name), replyTo)
			if err != nil {
				fmt.Fprintln(os.Stderr, "send message:", err)
			}
		}()
	})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
