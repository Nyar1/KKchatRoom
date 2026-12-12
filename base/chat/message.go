package chat

import (
	"bytes"
	"encoding/json"
	"time"
)

const (
	MsgTypeText  = "TEXT"
	MsgTypePic   = "PICTURE"
	MsgTypeVoice = "VOICE"
	MsgTypeTest  = "TEST"
)

// 聊天内容结构
type Message struct {
	MessageID   string `json:"messageId" gorm:"comment:消息的唯一标识"`
	MessageType string `json:"messageType" gorm:"comment:消息的类型"`
	Content     string `json:"content" gorm:"comment:消息内容"`

	HubID    string `json:"hubId" gorm:"comment:消息所属聊天id"`
	SenderID string `json:"senderId" gorm:"comment:消息的发出者id"`

	CreatedAt int64 `json:"createdAt" gorm:"autoCreateTime:milli;comment:消息创建时间，毫秒"`
	UpdatedAt int64 `json:"updatedAt" gorm:"autoUpdateTime:milli;comment:消息更新时间，毫秒"`

	Sequence uint32 `json:"sequence" gorm:"comment:消息的序号"`
	Hidden   bool   `json:"hidden" gorm:"comment:是否隐藏"`
}

func NewMessage() Message {
	now := time.Now().UnixMilli()
	return Message{
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (message *Message) Check(c *Client) {
	now := time.Now().UnixMilli()
	message.Content = string(bytes.TrimSpace(bytes.Replace([]byte(message.Content), newline, space, -1)))
	message.CreatedAt = now
	message.UpdatedAt = now
	message.HubID = c.hub.HubID
	message.SenderID = c.KKUId
}

func SendMessage(dispatcherReq *DispatcherReq) {
	content := dispatcherReq.ActionBody.Content
	message := Message{}
	if err := json.Unmarshal(content, &message); err != nil {
		message = NewMessage()
		message.Content = string(content)
		message.MessageType = MsgTypeTest
	}
	message.Check(dispatcherReq.Client)
	//判断服务中有无hub，没有就生成
	if !HasHub(message.HubID) {
		hub := LoadHub(message.HubID)
		AddHub(hub)
	}
	hub := dispatcher.Hubs[message.HubID]
	//存入mysql todo
	//发送给在线client
	for client := range hub.clients {
		if c, ok := dispatcher.Clients[client.KKUId]; ok {
			c.send <- message
		}
	}
	//dispatcherReq.Client.hub.broadcast <- message
}
