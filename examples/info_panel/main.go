package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"durakonline"
)

const accountsFile = "./accounts.txt"

func main() {
	tokens, err := loadTokens(accountsFile)
	if err != nil {
		log.Fatal(err)
	}

	for _, token := range tokens {
		if err := printAccount(token); err != nil {
			fmt.Fprintf(os.Stderr, "token %s: %v\n", token, err)
		}
	}
}

func printAccount(token string) error {
	c, err := durakonline.NewClient(durakonline.Config{ServerID: durakonline.ServerSapphire})
	if err != nil {
		return err
	}
	defer c.Shutdown()

	if _, err := c.Authorization.SigninByAccessToken(token); err != nil {
		return fmt.Errorf("auth: %w", err)
	}

	user, err := c.GetUserInfo(c.UID)
	if err != nil {
		return fmt.Errorf("get user info: %w", err)
	}

	fmt.Printf(`
Токен:           %s
Ник:             %s
Баланс:          %v
Рейтинг:         %v
Победы:          %v
Победы за сезон: %v

Смайлики:
  Мишки:     %s
  Роботы:    %s
  Вампиры:   %s
  Львы:      %s
  Гномы:     %s
  Единороги: %s
  Быки:      %s
  Тигры:     %s
  Крысы:     %s

Рубашки:
  Покерные:  %s
  Русские:   %s
`,
		token,
		user.Name,
		c.Info["points"],
		c.Info["score"],
		c.Info["wins"],
		infoInt(c.Info, "wins_s"),
		collStr(user.Coll, "smile_bear", 25),
		collStr(user.Coll, "smile_robot", 25),
		collStr(user.Coll, "smile_vampire", 25),
		collStr(user.Coll, "smile_lion", 25),
		collStr(user.Coll, "smile_gnome", 25),
		collStr(user.Coll, "smile_unicorn", 25),
		collStr(user.Coll, "smile_bull", 25),
		collStr(user.Coll, "smile_tiger", 25),
		collStr(user.Coll, "smile_rat", 25),
		collStr(user.Coll, "shirt_bicycle", 52),
		collStr(user.Coll, "shirt_rstyle", 52),
	)
	return nil
}
func collStr(coll map[string]interface{}, key string, max int) string {
	n := collCount(coll, key)
	mark := "-"
	if n >= max {
		mark = "+"
	}
	return fmt.Sprintf("%d %s", n, mark)
}
func collCount(coll map[string]interface{}, key string) int {
	entry, ok := coll[key].(map[string]interface{})
	if !ok {
		return 0
	}
	items, ok := entry["items"].(map[string]interface{})
	if !ok {
		return 0
	}
	return len(items)
}
func infoInt(info map[string]interface{}, key string) interface{} {
	if v, ok := info[key]; ok {
		return v
	}
	return 0
}
func loadTokens(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var tokens []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		t := strings.TrimSpace(sc.Text())
		if t != "" {
			tokens = append(tokens, t)
		}
	}
	return tokens, sc.Err()
}
