package durakonline

import "encoding/json"

type FormatLanguage struct {
	Ru string `json:"ru"`
	En string `json:"en"`
}
type GetSessionKey struct {
	Key string `json:"key"`
}
type Register struct {
	Token string `json:"token"`
}
type User struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Avatar  *string `json:"avatar"`
	Dtp     string  `json:"dtp"`
	Frame   string  `json:"frame"`
	Achieve string  `json:"achieve"`
	PW      int     `json:"pw"`
}
type UserInfo struct {
	ID         int                    `json:"id"`
	Name       string                 `json:"name"`
	Avatar     *string                `json:"avatar"`
	PW         int                    `json:"pw"`
	Wins       int                    `json:"wins"`
	PointsWin  int                    `json:"points_win"`
	Score      int                    `json:"score"`
	Dtp        string                 `json:"dtp"`
	Frame      string                 `json:"frame"`
	Achieve    string                 `json:"achieve"`
	TBronze    int                    `json:"t_bronze"`
	TSilver    int                    `json:"t_silver"`
	TGold      int                    `json:"t_gold"`
	WinsS      int                    `json:"wins_s"`
	PointsWinS int                    `json:"points_win_s"`
	ScoreS     int                    `json:"score_s"`
	Ach        []int                  `json:"ach"`
	Achieves   []string               `json:"achieves"`
	Assets     []string               `json:"assets"`
	Coll       map[string]interface{} `json:"coll"`
}
type FriendInfo struct {
	User User `json:"user"`
	Kind Kind `json:"kind"`
	New  bool `json:"new"`
}
type Message struct {
	ID      int     `json:"id"`
	Dtc     string  `json:"dtc"`
	From    int     `json:"from"`
	To      int     `json:"to"`
	Msg     string  `json:"msg"`
	Kind    *string `json:"kind,omitempty"`
	Payload *string `json:"payload,omitempty"`
}
type Conversation struct {
	ID    int                    `json:"id"`
	Begin bool                   `json:"begin"`
	Users map[string]interface{} `json:"users"`
	Data  []Message              `json:"data"`
}
type GameRoom struct {
	ID       int  `json:"id"`
	Players  int  `json:"players"`
	Position int  `json:"position"`
	Deck     int  `json:"deck"`
	Timeout  int  `json:"timeout"`
	SW       bool `json:"sw"`
	CH       bool `json:"ch"`
	DR       bool `json:"dr"`
	NB       bool `json:"nb"`
	Bet      int  `json:"bet"`
	Fast     bool `json:"fast"`
}
type GameInList struct {
	ID   int    `json:"id"`
	P    int    `json:"p"`
	CP   int    `json:"cp"`
	Bet  int    `json:"bet"`
	Name string `json:"name"`
	PR   bool   `json:"pr"`
	NB   bool   `json:"nb"`
	DR   bool   `json:"dr"`
	SW   bool   `json:"sw"`
	CH   bool   `json:"ch"`
	Fast bool   `json:"fast"`
}
type Achieve struct {
	ID     string          `json:"id"`
	Index  int             `json:"index"`
	Mask   int             `json:"mask"`
	Level  int             `json:"level"`
	Sort   int             `json:"sort"`
	Name   FormatLanguage  `json:"name"`
	Desc   *FormatLanguage `json:"desc,omitempty"`
	Price  *int            `json:"price,omitempty"`
	Hidden bool            `json:"hidden"`
}
type Achieves struct {
	Items []Achieve `json:"items"`
}
type Smile struct {
	ID     string          `json:"id"`
	Index  int             `json:"index"`
	Mask   int             `json:"mask"`
	Level  int             `json:"level"`
	Name   FormatLanguage  `json:"name"`
	Desc   *FormatLanguage `json:"desc,omitempty"`
	Price  *int            `json:"price,omitempty"`
	Hidden bool            `json:"hidden"`
	Group  Group           `json:"group"`
}
type Frame struct {
	ID     string          `json:"id"`
	Index  int             `json:"index"`
	Mask   int             `json:"mask"`
	Level  int             `json:"level"`
	Name   FormatLanguage  `json:"name"`
	Hidden bool            `json:"hidden"`
	Desc   *FormatLanguage `json:"desc,omitempty"`
	Price  *int            `json:"price,omitempty"`
	Group  Group           `json:"group"`
}
type Shirt struct {
	ID     string          `json:"id"`
	Index  int             `json:"index"`
	Mask   int             `json:"mask"`
	Level  int             `json:"level"`
	Name   FormatLanguage  `json:"name"`
	Hidden bool            `json:"hidden"`
	Desc   *FormatLanguage `json:"desc,omitempty"`
	Price  *int            `json:"price,omitempty"`
	Group  Group           `json:"group"`
}
type Assets struct {
	Smile []Smile `json:"smile"`
	Shirt []Shirt `json:"shirt"`
}
type ItemPrice struct {
	ID       string                 `json:"id"`
	Name     map[string]interface{} `json:"name"`
	Price    *int                   `json:"price,omitempty"`
	Quantity *int                   `json:"quantity,omitempty"`
	Money    *int                   `json:"money,omitempty"`
	Link     *string                `json:"link,omitempty"`
}
type ItemsPrice struct {
	IDs []ItemPrice `json:"ids"`
}
type PurchaseIDs struct {
	IDs []json.RawMessage `json:"ids"`
}
type Bets struct {
	V []json.RawMessage `json:"v"`
}
type LeaderboardUser struct {
	UserID  int     `json:"user_id"`
	Name    string  `json:"name"`
	Dtp     string  `json:"dtp"`
	Avatar  *string `json:"avatar"`
	Score   int     `json:"score"`
	Count   int     `json:"count"`
	Place   int     `json:"place"`
	PW      int     `json:"pw"`
	Frame   string  `json:"frame"`
	Achieve string  `json:"achieve"`
}
type Leaderboard struct {
	Type string            `json:"type"`
	Kind string            `json:"kind"`
	Rows []LeaderboardUser `json:"rows"`
}

func decodeAs[T any](data map[string]interface{}) (*T, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	var result T
	if err := json.Unmarshal(b, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
