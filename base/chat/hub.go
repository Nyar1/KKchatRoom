package chat

// Hub 管理在线客户端，并将消息广播给所有客户端。
type Hub struct {
	//HUbID
	HubID string
	// 已注册的客户端。
	clients map[*Client]bool

	members map[string]interface{}

	// 接收客户端发来的消息的通道。
	broadcast chan Message

	// 接收客户端注册请求的通道。
	register chan *Client

	// 接收客户端退出请求的通道。
	unregister chan *Client

	// 下一个消息序号
	Sequence uint32 `json:"sequence" gorm:"comment:消息的序号"`
}

func (h *Hub) NextSequence() uint32 {
	h.Sequence++
	return h.Sequence
}

// NewHub 创建客户端管理器并初始化消息与连接管理通道。
func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
		members:    make(map[string]interface{}),
	}
}

// LoadHub 加载持久化中的聊天单位信息。
func LoadHub(hubID string) (*Hub, error) {
	hub := NewHub()
	hub.HubID = hubID
	hub.Sequence = 0 //todo 需要取持久化查询
	clientList := []string{`1937`, `115`}
	hub.clients = make(map[*Client]bool)
	for i := range clientList {
		hub.members[clientList[i]] = true
	}
	return hub, nil
}

// run 持续处理客户端注册、退出和消息广播。
func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
		case message := <-h.broadcast:
			message.Sequence = h.NextSequence()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}
