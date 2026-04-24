package durakonline

import (
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"time"
)

const authSecret = "oc3q7ingf978mx457fgk4587fg847"

type Authorization struct {
	client   *Client
	Platform string // "ios" or "android"
}

func (a *Authorization) GetSessionKey() (*GetSessionKey, error) {
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000") + "Z"
	data := map[string]interface{}{
		"command": "c",
		"l":       "ru",
		"tz":      "+02:00",
		"t":       now,
		"pl":      a.Platform,
		"p":       10,
	}
	if a.Platform == "ios" {
		data["v"] = "1.9.1.5"
		data["ios"] = "14.4"
		data["d"] = "iPhone8,4"
		data["n"] = "durak.ios"
	} else {
		data["v"] = "1.9.15"
		data["d"] = "xiaomi cactus"
		data["and"] = 28
		data["n"] = fmt.Sprintf("durak.%s", a.Platform)
	}

	if err := a.client.Send(data); err != nil {
		return nil, err
	}
	resp, err := a.client.Listen()
	if err != nil {
		return nil, err
	}
	return decodeAs[GetSessionKey](resp)
}
func (a *Authorization) Sign(key string) (map[string]interface{}, error) {
	raw := md5.Sum([]byte(key + authSecret))
	hash := base64.StdEncoding.EncodeToString(raw[:])
	if err := a.client.Send(map[string]interface{}{
		"command": "sign",
		"hash":    hash,
	}); err != nil {
		return nil, err
	}
	return a.client.Listen()
}
func (a *Authorization) SigninByAccessToken(token string) (int, error) {
	a.client.Token = token
	if err := a.client.Send(map[string]interface{}{
		"command": "auth",
		"token":   token,
	}); err != nil {
		return 0, err
	}

	authorized, err := a.client.GetData("authorized")
	if err != nil {
		return 0, err
	}
	if authorized["command"] == "err" {
		return 0, newErr(authorized)
	}

	uid := int(authorized["id"].(float64))
	a.client.UID = uid
	a.client.log.Debug("auth success", "tag", a.client.tag, "uid", uid)
	for {
		data, err := a.client.GetData("uu")
		if err != nil {
			return 0, err
		}
		k, _ := data["k"].(string)
		if k == "dtp" {
			break
		}
		if v, ok := data["v"]; ok && v != nil {
			a.client.Info[k] = v
		}
	}

	return uid, nil
}
func (a *Authorization) GoogleAuth(idToken string) (map[string]interface{}, error) {
	if err := a.client.Send(map[string]interface{}{
		"command":  "durak_google_auth",
		"id_token": idToken,
	}); err != nil {
		return nil, err
	}
	return a.client.Listen()
}
func (a *Authorization) GetCaptcha() (map[string]interface{}, error) {
	if err := a.client.Send(map[string]interface{}{
		"command": "get_captcha",
	}); err != nil {
		return nil, err
	}
	return a.client.GetData("captcha")
}
func (a *Authorization) Register(name, captcha string) (*Register, error) {
	if err := a.client.Send(map[string]interface{}{
		"command": "register",
		"name":    name,
		"captcha": captcha,
	}); err != nil {
		return nil, err
	}
	resp, err := a.client.GetData("set_token")
	if err != nil {
		return nil, err
	}
	return decodeAs[Register](resp)
}
