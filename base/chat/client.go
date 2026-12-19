package chat

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"io"
	"log/slog"
	"net/http"
	"time"
)

const (
	// 向客户端写入消息的超时时间。
	writeWait = 10 * time.Second

	// 等待 Pong 的超时时间
	pongWait = 10 * time.Minute

	// 心跳发送间隔
	pingPeriod = 30 * time.Second

	// 允许接收的客户端消息大小上限。
	maxMessageSize = 512
)

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// Client 表示一个在线客户端，保存连接和待发送消息。
type Client struct {
	conn *websocket.Conn
	send chan Message

	KKUId    string //
	KKcrName string
}

type ActioBody struct {
	Action  uint8
	Content []byte
}

// NewClient 创建客户端并初始化消息发送队列。
func NewClient(conn *websocket.Conn, r *http.Request) *Client {
	if len(TestUserMap) >= 2 {
		return nil
	}
	if _, ok := TestUserMap[`1937`]; !ok {
		TestUserMap[`1937`] = ``
		return &Client{
			//hub:      hub,
			conn:     conn,
			send:     make(chan Message, 256),
			KKUId:    `1937`,
			KKcrName: `KK`,
		}
	} else {
		TestUserMap[`115`] = ``
		return &Client{
			conn:     conn,
			send:     make(chan Message, 256),
			KKUId:    `115`,
			KKcrName: `QQ`,
		}
	}
}

// readPump 持续读取客户端消息，整理后交给 DispatcherBody 处理。
func (c *Client) readPump() {
	defer func() {
		c.close()
	}()
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error { c.conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })
	for {
		_, action, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err,
				websocket.CloseNormalClosure,
				websocket.CloseGoingAway,
			) {
				slog.Info("客户端正常断开", "userID", c.KKUId)
				return
			} else {
				slog.Error("客户端读取异常", "userID", c.KKUId, "err", err)
				return
			}
		}
		slog.Info(string(action))
		//把action传给Dispatcher
		actionBody := &ActioBody{}
		if err = json.Unmarshal(action, actionBody); err != nil {
			slog.Warn("请求格式错误", "err", err)
			continue
		}
		dispatcher.DisChan <- &DispatcherReq{
			Client:     c,
			ActionBody: actionBody,
		}
	}
}

// writePump 向客户端发送队列中的消息，并定期发送心跳。
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.close()
	}()
	for {
		select {
		case messageBody, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub 已关闭消息发送通道。
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			sendMessage(messageBody, w)

			//n := len(c.send)
			//for i := 0; i < n; i++ {
			//	w.Write(newline)
			//	sendMessage(<-c.send, w)
			//}
			if err = w.Close(); err != nil {
				if websocket.IsUnexpectedCloseError(
					err,
					websocket.CloseGoingAway,
					websocket.CloseAbnormalClosure,
				) {
					slog.Error(fmt.Sprintf("w.Close() err: %v", err))
				}
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			c.conn.WriteMessage(websocket.PingMessage, nil)
		}
	}
}

func sendMessage(messageBody Message, w io.WriteCloser) {
	message, err := json.Marshal(messageBody)
	if err != nil {
		slog.Error("writePump()", "json.Marshal(messageBody)", err.Error())
		return
	}
	w.Write(message)
}

func (c *Client) close() {
	delete(TestUserMap, c.KKUId)
	c.conn.Close()
	slog.Info(fmt.Sprintf(`用户%v已断开`, c.KKUId))
}
