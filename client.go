package durakonline

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"sync"
)

type Client struct {
	UID   int
	Info  map[string]interface{}
	Token string

	Authorization *Authorization
	Game          *Game
	Friend        *Friend
	conn          net.Conn
	receive       chan map[string]interface{}
	closing       chan struct{}
	done          chan struct{}

	shutdownOnce     sync.Once
	wg               sync.WaitGroup
	mu               sync.RWMutex
	handlers         map[string][]func(map[string]interface{})
	initHandlers     []func()
	shutdownHandlers []func()
	errHandler       func(error)

	tag string
	log *slog.Logger
}
type Config struct {
	ServerID Server
	IP       string
	Port     int
	Proxy    string
	Debug    bool
	Tag      string
}

func NewClient(cfg Config) (*Client, error) {
	level := slog.LevelInfo
	if cfg.Debug {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

	c := &Client{
		Info:     make(map[string]interface{}),
		receive:  make(chan map[string]interface{}, 4096),
		closing:  make(chan struct{}),
		done:     make(chan struct{}),
		handlers: make(map[string][]func(map[string]interface{})),
		tag:      cfg.Tag,
		log:      logger,
	}
	c.Authorization = &Authorization{client: c, Platform: "ios"}
	c.Game = &Game{client: c}
	c.Friend = &Friend{client: c}

	if err := c.connect(cfg); err != nil {
		return nil, err
	}

	key, err := c.Authorization.GetSessionKey()
	if err != nil {
		return nil, fmt.Errorf("get session key: %w", err)
	}
	if _, err := c.Authorization.Sign(key.Key); err != nil {
		return nil, fmt.Errorf("sign: %w", err)
	}

	return c, nil
}
func (c *Client) GetUserInfo(userID int) (*UserInfo, error) {
	if err := c.Send(map[string]interface{}{
		"command": "get_user_info",
		"id":      userID,
	}); err != nil {
		return nil, err
	}
	data, err := c.GetData("user_info")
	if err != nil {
		return nil, err
	}
	if data["command"] != "user_info" {
		return nil, newErr(data)
	}
	return decodeAs[UserInfo](data)
}
func (c *Client) UpdateAvatar(base64Data string) error {
	return c.Send(map[string]interface{}{
		"command": "update_avatar",
		"base64":  base64Data,
	})
}
func (c *Client) UpdateName(nickname string) error {
	return c.Send(map[string]interface{}{
		"command": "update_name",
		"value":   nickname,
	})
}
func (c *Client) Complaint(userID int) error {
	return c.Send(map[string]interface{}{
		"command": "complaint",
		"id":      userID,
	})
}
func (c *Client) GetAssets() (*Assets, error) {
	if err := c.Send(map[string]interface{}{"command": "get_assets"}); err != nil {
		return nil, err
	}
	data, err := c.GetData("assets")
	if err != nil {
		return nil, err
	}
	return decodeAs[Assets](data)
}
func (c *Client) AssetSelect(assetID string) (map[string]interface{}, error) {
	if err := c.Send(map[string]interface{}{
		"command": "asset_select",
		"id":      assetID,
	}); err != nil {
		return nil, err
	}
	return c.GetData("uu")
}
func (c *Client) BuyAsset(assetID string) error {
	return c.Send(map[string]interface{}{"command": "buy_asset", "id": assetID})
}
func (c *Client) GetAchieves() (*Achieves, error) {
	if err := c.Send(map[string]interface{}{"command": "get_achieves"}); err != nil {
		return nil, err
	}
	data, err := c.GetData("achieves")
	if err != nil {
		return nil, err
	}
	return decodeAs[Achieves](data)
}
func (c *Client) AchieveSelect(achieveID string) error {
	return c.Send(map[string]interface{}{"command": "achieve_select", "id": achieveID})
}
func (c *Client) GetPremPrice() (*ItemsPrice, error) {
	if err := c.Send(map[string]interface{}{"command": "get_prem_price"}); err != nil {
		return nil, err
	}
	data, err := c.GetData("prem_price")
	if err != nil {
		return nil, err
	}
	return decodeAs[ItemsPrice](data)
}
func (c *Client) GetPointsPrice() (*ItemsPrice, error) {
	if err := c.Send(map[string]interface{}{"command": "get_points_price"}); err != nil {
		return nil, err
	}
	data, err := c.GetData("points_price")
	if err != nil {
		return nil, err
	}
	return decodeAs[ItemsPrice](data)
}
func (c *Client) BuyPrem(id int) error {
	return c.Send(map[string]interface{}{
		"command": "buy_prem",
		"id":      fmt.Sprintf("com.rstgames.durak.prem.%d", id),
	})
}
func (c *Client) BuyPoints(id int) (map[string]interface{}, error) {
	if err := c.Send(map[string]interface{}{
		"command": "buy_points",
		"id":      fmt.Sprintf("com.rstgames.durak.points.%d", id),
	}); err != nil {
		return nil, err
	}
	return c.Listen()
}
func (c *Client) VerifyPurchase(signature, purchaseData string) error {
	return c.Send(map[string]interface{}{
		"command":       "verify_purchase",
		"signature":     signature,
		"purchase_data": purchaseData,
	})
}
func (c *Client) GetPurchaseIDs() (*PurchaseIDs, error) {
	if err := c.Send(map[string]interface{}{"command": "get_android_purchase_ids"}); err != nil {
		return nil, err
	}
	data, err := c.GetData("android_purchase_ids")
	if err != nil {
		return nil, err
	}
	return decodeAs[PurchaseIDs](data)
}
func (c *Client) GetBets() (*Bets, error) {
	if err := c.Send(map[string]interface{}{"command": "gb"}); err != nil {
		return nil, err
	}
	data, err := c.GetData("bets")
	if err != nil {
		return nil, err
	}
	return decodeAs[Bets](data)
}
func (c *Client) GetServer() error {
	return c.Send(map[string]interface{}{"command": "get_server"})
}
func (c *Client) SaveNote(note string, userID, color int) error {
	return c.Send(map[string]interface{}{
		"command": "save_note",
		"note":    note,
		"color":   color,
		"id":      userID,
	})
}
func (c *Client) SendUserMessageCode(code, content string) error {
	return c.Send(map[string]interface{}{
		"command": "send_user_msg_code",
		"code":    code,
		"msg":     content,
	})
}
func (c *Client) GiftCollItem(itemID int, collID string, to int) (map[string]interface{}, error) {
	if err := c.Send(map[string]interface{}{
		"command": "gift_coll_item",
		"item_id": itemID,
		"coll_id": collID,
		"to_id":   to,
	}); err != nil {
		return nil, err
	}
	return c.Listen()
}
func (c *Client) LeaderboardGetTop(lbType string, season bool) (*Leaderboard, error) {
	if err := c.Send(map[string]interface{}{
		"command": lbPrefix(season) + "lb_get_top",
		"type":    lbType,
	}); err != nil {
		return nil, err
	}
	data, err := c.GetData("lb")
	if err != nil {
		return nil, err
	}
	return decodeAs[Leaderboard](data)
}
func (c *Client) LeaderboardGetByUser(userID int, lbType string, season bool) (*Leaderboard, error) {
	if err := c.Send(map[string]interface{}{
		"command": lbPrefix(season) + "lb_get_by_user",
		"user_id": userID,
		"type":    lbType,
	}); err != nil {
		return nil, err
	}
	data, err := c.GetData("lb")
	if err != nil {
		return nil, err
	}
	return decodeAs[Leaderboard](data)
}
func (c *Client) LeaderboardGetByPlaceDown(place int, lbType string, season bool) (*Leaderboard, error) {
	if err := c.Send(map[string]interface{}{
		"command": lbPrefix(season) + "lb_get_by_place_down",
		"place":   place,
		"type":    lbType,
	}); err != nil {
		return nil, err
	}
	data, err := c.GetData("lb")
	if err != nil {
		return nil, err
	}
	return decodeAs[Leaderboard](data)
}

func lbPrefix(season bool) string {
	if season {
		return "s_"
	}
	return ""
}
