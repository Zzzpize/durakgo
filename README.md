# durakgo

A Go client library for the Durak Online game API.

> **Note:** This library was written against the server protocol as it existed in 2023.
> The game developers may have changed authentication tokens, commands, or other
> protocol details since then, so some features may work intermittently or not at all.

---

## Install

```bash
go get durakonline
```
---

## Getting an access token

The access token can be obtained by sniffing the app's HTTPS traffic using
[HttpCanary](https://trashbox.ru/link/httpcanary-android) on Android (no root required).

1. Install **HttpCanary** and start capturing traffic.
2. Launch **Durak Online** and log in.
3. In HttpCanary, find a request to `rstgames.com` and look for the `token` field in the payload.
---

## Quick start

```go
import "durakonline"

c, err := durakonline.NewClient(durakonline.Config{})
if err != nil {
    log.Fatal(err)
}
defer c.Shutdown()

uid, err := c.Authorization.SigninByAccessToken("your-access-token")
if err != nil {
    log.Fatal(err)
}
```

---

## Configuration

```go
c, err := durakonline.NewClient(durakonline.Config{
    ServerID: durakonline.ServerSapphire, // specific server; empty = random
    Proxy:    "login@password:ip:port",   // SOCKS5 proxy (optional)
    Debug:    true,                       // verbose protocol logging
    Tag:      "bot1",                     // label for log lines
})
```

Available servers: `ServerDiamond`, `ServerSapphire`, `ServerRuby`, `ServerEmerald`,
`ServerAmethyst`, `ServerAquamarine`, `ServerTopaz`, `ServerOpal`, `ServerAmber`,
`ServerJade`, `ServerOnyx`, `ServerLazurite`, `ServerPearls`, `ServerAlexandrite`.

---

## Authentication

```go
// Sign in with an existing access token
uid, err := c.Authorization.SigninByAccessToken("token")

// Register a new account
reg, err := c.Authorization.Register("nickname", "")

// Sign in with Google
resp, err := c.Authorization.GoogleAuth("id_token")
```

---

## Game

```go
// Create a game
game, err := c.Game.Create(durakonline.DefaultCreateOptions())

// Join an existing game
game, err := c.Game.Join(gameID, "")

// In-game actions
c.Game.Turn("6h")                   // attack with six of hearts
c.Game.Beat("7h", "6h")            // beat 6h with 7h
c.Game.Feed("8h")                  // add card to the pile
c.Game.Take()                      // pick up cards
c.Game.Pass()                      // pass
c.Game.Done()                      // signal done
c.Game.Leave(game.ID)

// Matchmaking
games, err := c.Game.LookupStart(durakonline.DefaultLookupFilter())
c.Game.LookupStop()
```

---

## Friends & messages

```go
friends, err := c.Friend.GetList()
c.Friend.SendRequest(userID)
c.Friend.Accept(friendID)
c.Friend.Delete(friendID)

msg, err := c.Friend.SendMessage("hello!", toUserID)
conv, err := c.Friend.GetConversation(userID)
```

---

## Event handlers

Handlers are called from the internal receive goroutine.
**Do not call `Listen` or `GetData` directly inside a handler** — use a goroutine instead.

```go
c.On("user_msg", func(msg map[string]interface{}) {
    from := int(msg["from"].(float64))
    name, _ := msg["name"].(string)

    go func() {
        c.Friend.SendMessage(">>"+name+", hello!", from)
    }()
})

c.On("all", func(msg map[string]interface{}) {
    fmt.Println("event:", msg["command"])
})

c.OnError(func(err error) {
    log.Println("connection error:", err)
})
```

---

## Examples

See [`examples/bot`](examples/bot/main.go) for a message-reply bot and
[`examples/info_panel`](examples/info_panel/main.go) for a multi-account info viewer.
