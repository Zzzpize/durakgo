package durakonline

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

const apiURL = "http://static.rstgames.com/durak/"

func (c *Client) connect(cfg Config) error {
	ip := cfg.IP
	port := cfg.Port

	if ip == "" {
		servers, err := fetchServers()
		if err != nil {
			return fmt.Errorf("fetch servers: %w", err)
		}
		userServers, ok := servers["user"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("invalid server list")
		}

		var serverData map[string]interface{}
		if cfg.ServerID != "" {
			v, ok := userServers[string(cfg.ServerID)]
			if !ok {
				return fmt.Errorf("server %q not found", cfg.ServerID)
			}
			serverData = v.(map[string]interface{})
		} else {
			keys := make([]string, 0, len(userServers))
			for k := range userServers {
				keys = append(keys, k)
			}
			serverData = userServers[keys[rand.IntN(len(keys))]].(map[string]interface{})
		}

		ip = serverData["host"].(string)
		port = int(serverData["port"].(float64))
	}

	addr := net.JoinHostPort(ip, fmt.Sprintf("%d", port))

	var conn net.Conn
	var err error

	if cfg.Proxy != "" {
		dialer, dErr := buildProxyDialer(cfg.Proxy)
		if dErr != nil {
			return fmt.Errorf("build proxy dialer: %w", dErr)
		}
		conn, err = dialer.Dial("tcp", addr)
	} else {
		conn, err = net.DialTimeout("tcp", addr, 10*time.Second)
	}
	if err != nil {
		return fmt.Errorf("dial %s: %w", addr, err)
	}

	c.conn = conn
	c.wg.Add(1)
	go c.receiveLoop()

	return nil
}
func fetchServers() (map[string]interface{}, error) {
	resp, err := http.Get(apiURL + "servers.json")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}
func buildProxyDialer(proxyStr string) (proxy.Dialer, error) {
	replaced := strings.Replace(proxyStr, "@", ":", 1)
	parts := strings.SplitN(replaced, ":", 4)
	if len(parts) != 4 {
		return nil, fmt.Errorf("proxy must be login@password:ip:port, got %q", proxyStr)
	}
	auth := &proxy.Auth{User: parts[0], Password: parts[1]}
	addr := parts[2] + ":" + parts[3]
	return proxy.SOCKS5("tcp", addr, auth, proxy.Direct)
}
func (c *Client) Send(data map[string]interface{}) error {
	c.mu.RLock()
	conn := c.conn
	c.mu.RUnlock()
	if conn == nil {
		return fmt.Errorf("not connected")
	}

	command, _ := data["command"].(string)
	payload := make(map[string]interface{}, len(data))
	for k, v := range data {
		if k != "command" {
			payload[k] = v
		}
	}

	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	msg := command
	if string(jsonBytes) != "{}" {
		msg += string(jsonBytes)
	}
	msg += "\n"

	c.log.Debug("send", "tag", c.tag, "msg", strings.TrimRight(msg, "\n"))

	_, err = conn.Write([]byte(msg))
	return err
}
func (c *Client) Listen() (map[string]interface{}, error) {
	select {
	case msg, ok := <-c.receive:
		if !ok {
			return nil, fmt.Errorf("connection closed")
		}
		return msg, nil
	case <-c.closing:
		return nil, fmt.Errorf("connection closed")
	case <-time.After(5 * time.Second):
		return nil, fmt.Errorf("timeout waiting for message")
	}
}
func (c *Client) GetData(command string) (map[string]interface{}, error) {
	for {
		data, err := c.Listen()
		if err != nil {
			return nil, err
		}
		cmd, _ := data["command"].(string)
		if cmd == command || cmd == "err" || cmd == "alert" {
			return data, nil
		}
	}
}
func (c *Client) On(command string, handler func(map[string]interface{})) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[command] = append(c.handlers[command], handler)
}
func (c *Client) OnInit(handler func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.initHandlers = append(c.initHandlers, handler)
}
func (c *Client) OnShutdown(handler func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.shutdownHandlers = append(c.shutdownHandlers, handler)
}
func (c *Client) OnError(handler func(error)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.errHandler = handler
}
func (c *Client) Shutdown() {
	c.shutdownOnce.Do(func() {
		close(c.closing)
		if c.conn != nil {
			c.conn.Close()
		}
		<-c.done
	})
}
func (c *Client) receiveLoop() {
	defer func() {
		close(c.receive)
		close(c.done)
		c.wg.Done()
	}()

	c.mu.RLock()
	for _, h := range c.initHandlers {
		h()
	}
	c.mu.RUnlock()

	reader := bufio.NewReader(c.conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			select {
			case <-c.closing:
			default:
				if err != io.EOF {
					c.fireError(err)
				}
			}
			break
		}

		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			continue
		}

		msg, err := parseLine(line)
		if err != nil {
			c.log.Debug("parse error", "line", line, "err", err)
			continue
		}

		c.log.Debug("recv", "tag", c.tag, "msg", msg)

		cmd, _ := msg["command"].(string)
		c.mu.RLock()
		for _, h := range c.handlers[cmd] {
			h(msg)
		}
		for _, h := range c.handlers["all"] {
			h(msg)
		}
		c.mu.RUnlock()

		select {
		case c.receive <- msg:
		case <-c.closing:
			break
		default:
			c.log.Debug("receive channel full, dropping", "command", cmd)
		}
	}

	c.mu.RLock()
	for _, h := range c.shutdownHandlers {
		h()
	}
	c.mu.RUnlock()
}
func parseLine(line string) (map[string]interface{}, error) {
	pos := strings.IndexByte(line, '{')
	if pos < 0 {
		return nil, fmt.Errorf("no JSON body in %q", line)
	}
	command := line[:pos]
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(line[pos:]), &data); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	data["command"] = command
	return data, nil
}
func (c *Client) fireError(err error) {
	c.mu.RLock()
	h := c.errHandler
	c.mu.RUnlock()
	if h != nil {
		h(err)
	}
}
