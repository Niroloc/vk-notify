package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

var (
	vkToken = os.Getenv("VK_TOKEN")
	groupID = os.Getenv("VK_GROUP_ID")
	tgToken = os.Getenv("TG_TOKEN")
	admins  = strings.Split(os.Getenv("TG_ADMINS"), ",")
)

func vk(method string, params url.Values, out any) error {
	params.Set("access_token", vkToken)
	params.Set("v", "5.199")
	resp, err := http.PostForm("https://api.vk.com/method/"+method, params)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var r struct {
		Response json.RawMessage
		Error    *struct {
			Msg string `json:"error_msg"`
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return err
	}
	if r.Error != nil {
		return fmt.Errorf("%s: %s", method, r.Error.Msg)
	}
	return json.Unmarshal(r.Response, out)
}

func notify(text string) {
	var unread struct{ Count int }
	if err := vk("messages.getConversations", url.Values{"group_id": {groupID}, "filter": {"unread"}, "count": {"0"}}, &unread); err != nil {
		log.Println(err)
	}
	msg := fmt.Sprintf("%s\n\nНепрочитанных: %d", text, unread.Count)
	for _, id := range admins {
		resp, err := http.PostForm("https://api.telegram.org/bot"+tgToken+"/sendMessage",
			url.Values{"chat_id": {strings.TrimSpace(id)}, "text": {msg}})
		if err != nil {
			log.Println(err)
			continue
		}
		resp.Body.Close()
	}
}

// На любое сообщение боту отвечает ID чата — чтобы его можно было добавить в TG_ADMINS.
func replyIDs() {
	offset := 0
	for {
		resp, err := http.Get(fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?timeout=50&offset=%d", tgToken, offset))
		if err != nil {
			log.Println(err)
			time.Sleep(5 * time.Second)
			continue
		}
		var r struct {
			Result []struct {
				UpdateID int `json:"update_id"`
				Message  *struct{ Chat struct{ ID int64 } }
			}
		}
		err = json.NewDecoder(resp.Body).Decode(&r)
		resp.Body.Close()
		if err != nil {
			log.Println(err)
			time.Sleep(5 * time.Second)
			continue
		}
		for _, u := range r.Result {
			offset = u.UpdateID + 1
			if u.Message == nil {
				continue
			}
			id := fmt.Sprint(u.Message.Chat.ID)
			resp, err := http.PostForm("https://api.telegram.org/bot"+tgToken+"/sendMessage",
				url.Values{"chat_id": {id}, "text": {"Ваш ID: " + id}})
			if err != nil {
				log.Println(err)
				continue
			}
			resp.Body.Close()
		}
	}
}

func main() {
	go replyIDs()
	for {
		var s struct{ Key, Server, Ts string }
		if err := vk("groups.getLongPollServer", url.Values{"group_id": {groupID}}, &s); err != nil {
			log.Fatal(err)
		}
		for {
			resp, err := http.Get(fmt.Sprintf("%s?act=a_check&key=%s&ts=%s&wait=25", s.Server, s.Key, s.Ts))
			if err != nil {
				log.Println(err)
				time.Sleep(time.Second)
				break
			}
			var lp struct {
				Ts      string
				Updates []struct {
					Type   string
					Object struct{ Message struct{ Text string } }
				}
			}
			err = json.NewDecoder(resp.Body).Decode(&lp)
			resp.Body.Close()
			if err != nil || lp.Ts == "" { // failed: переподключаемся
				break
			}
			s.Ts = lp.Ts
			for _, u := range lp.Updates {
				if u.Type == "message_new" {
					notify(u.Object.Message.Text)
				}
			}
		}
	}
}
