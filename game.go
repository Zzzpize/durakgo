package durakonline

type Game struct {
	client *Client
}

func (g *Game) Create(opts CreateOptions) (*GameRoom, error) {
	data := map[string]interface{}{
		"command": "create",
		"bet":     opts.Bet,
		"players": opts.Players,
		"deck":    opts.Deck,
		"fast":    opts.Fast,
		"sw":      opts.SW,
		"nb":      opts.NB,
		"ch":      opts.CH,
		"dr":      opts.DR,
	}
	if opts.Password != "" {
		data["password"] = opts.Password
	}
	if err := g.client.Send(data); err != nil {
		return nil, err
	}
	resp, err := g.client.GetData("game")
	if err != nil {
		return nil, err
	}
	if resp["command"] == "err" {
		return nil, newErr(resp)
	}
	return decodeAs[GameRoom](resp)
}
func (g *Game) Join(gameID int, password string) (*GameRoom, error) {
	data := map[string]interface{}{
		"command": "join",
		"id":      gameID,
	}
	if password != "" {
		data["password"] = password
	}
	if err := g.client.Send(data); err != nil {
		return nil, err
	}
	resp, err := g.client.GetData("game")
	if err != nil {
		return nil, err
	}
	cmd, _ := resp["command"].(string)
	if cmd == "err" || cmd == "alert" {
		return nil, newErr(resp)
	}
	return decodeAs[GameRoom](resp)
}
func (g *Game) Rejoin(gameID, position int) (*GameRoom, error) {
	if err := g.client.Send(map[string]interface{}{
		"command": "rejoin",
		"p":       position,
		"id":      gameID,
	}); err != nil {
		return nil, err
	}
	resp, err := g.client.GetData("game")
	if err != nil {
		return nil, err
	}
	if resp["command"] == "err" {
		return nil, newErr(resp)
	}
	return decodeAs[GameRoom](resp)
}
func (g *Game) Leave(gameID int) (map[string]interface{}, error) {
	data := map[string]interface{}{"command": "leave"}
	if gameID > 0 {
		data["id"] = gameID
	}
	if err := g.client.Send(data); err != nil {
		return nil, err
	}
	return g.client.GetData("uu")
}
func (g *Game) Publish() error {
	return g.client.Send(map[string]interface{}{"command": "game_publish"})
}
func (g *Game) Ready() error {
	return g.client.Send(map[string]interface{}{"command": "ready"})
}
func (g *Game) Surrender() error {
	return g.client.Send(map[string]interface{}{"command": "surrender"})
}
func (g *Game) PlayerSwap(position int) error {
	return g.client.Send(map[string]interface{}{
		"command": "player_swap",
		"id":      position,
	})
}
func (g *Game) Invite(userID int) error {
	return g.client.Send(map[string]interface{}{
		"command": "invite_to_game",
		"user_id": userID,
	})
}
func (g *Game) Turn(card string) error {
	return g.client.Send(map[string]interface{}{"command": "t", "c": card})
}
func (g *Game) Feed(card string) error {
	return g.client.Send(map[string]interface{}{"command": "f", "c": card})
}
func (g *Game) Beat(card, cardToBeat string) error {
	return g.client.Send(map[string]interface{}{
		"command": "b",
		"c":       cardToBeat,
		"b":       card,
	})
}
func (g *Game) Take() error {
	return g.client.Send(map[string]interface{}{"command": "take"})
}
func (g *Game) Pass() error {
	return g.client.Send(map[string]interface{}{"command": "pass"})
}
func (g *Game) Done() error {
	return g.client.Send(map[string]interface{}{"command": "done"})
}
func (g *Game) ReportTrick(card, cardBeaten string) error {
	return g.client.Send(map[string]interface{}{
		"command": "chb",
		"c":       cardBeaten,
		"b":       card,
	})
}
func (g *Game) ForwardCard(card string) error {
	return g.client.Send(map[string]interface{}{"command": "s", "c": card})
}
func (g *Game) GetHands() error {
	return g.client.Send(map[string]interface{}{"command": "get_hands"})
}
func (g *Game) GetTable() error {
	return g.client.Send(map[string]interface{}{"command": "get_table"})
}
func (g *Game) SendSmile(smileID int) error {
	return g.client.Send(map[string]interface{}{"command": "smile", "id": smileID})
}
func (g *Game) LookupStart(f LookupFilter) ([]*GameInList, error) {
	if err := g.client.Send(map[string]interface{}{
		"command": "lookup_start",
		"betMin":  f.BetMin,
		"betMax":  f.BetMax,
		"pr":      []interface{}{f.Private, false},
		"fast":    []interface{}{f.Fast},
		"sw":      []interface{}{f.SW},
		"nb":      f.NB,
		"ch":      []interface{}{f.CH},
		"players": f.Players,
		"deck":    f.Deck,
		"dr":      []interface{}{f.DR},
		"status":  "open",
	}); err != nil {
		return nil, err
	}
	resp, err := g.client.GetData("gl")
	if err != nil {
		return nil, err
	}
	rawGames, _ := resp["g"].([]interface{})
	games := make([]*GameInList, 0, len(rawGames))
	for _, raw := range rawGames {
		m, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		g, err := decodeAs[GameInList](m)
		if err != nil {
			continue
		}
		games = append(games, g)
	}
	return games, nil
}
func (g *Game) LookupStop() error {
	return g.client.Send(map[string]interface{}{"command": "lookup_stop"})
}

type CreateOptions struct {
	Bet      int
	Password string
	Players  int
	Deck     int
	Fast     bool
	SW       bool
	NB       bool
	CH       bool
	DR       bool
}

func DefaultCreateOptions() CreateOptions {
	return CreateOptions{
		Bet:     100,
		Players: 2,
		Deck:    24,
		SW:      true,
		NB:      true,
		DR:      true,
	}
}

type LookupFilter struct {
	BetMin  int
	BetMax  int
	Private bool
	Fast    bool
	SW      bool
	NB      []interface{}
	CH      bool
	Players []interface{}
	Deck    []interface{}
	DR      bool
}

func DefaultLookupFilter() LookupFilter {
	return LookupFilter{
		BetMin:  100,
		BetMax:  2500,
		Fast:    true,
		SW:      true,
		NB:      []interface{}{false, true},
		Players: []interface{}{2, 3, 4, 5, 6},
		Deck:    []interface{}{24, 36, 52},
		DR:      true,
	}
}
