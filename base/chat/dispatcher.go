package chat

import "log/slog"

// 聊天处理器 用来处理用户的不同动作
type DispatcherBody struct {
	DisChan chan *DispatcherReq
	Clients map[string]*Client // 用户ID → 在线连接，暂按一人一连接
	Hubs    map[string]*Hub    // HubID → 活跃会话
}

var dispatcher *DispatcherBody

func NewDispatcher() *DispatcherBody {
	return &DispatcherBody{
		DisChan: make(chan *DispatcherReq, 1024),
		Clients: make(map[string]*Client),
		Hubs:    make(map[string]*Hub),
	}
}

func InitDispatcher() {
	dispatcher = NewDispatcher()
	go dispatcher.Handle()
}

type DispatcherReq struct {
	Client     *Client
	ActionBody *ActioBody
}

const (
	Action_Unknown      uint8 = iota // 未知动作
	Action_SendMsg                   // 发送聊天消息
	Action_GetFriends                // 查询好友列表
	Action_AddFriend                 // 发送好友申请
	Action_DeleteFriend              // 删除好友
	Action_ReviewFriend              // 审核好友申请
	Action_CreateGroup               // 创建群聊
	Action_JoinGroup                 // 申请入群
	Action_ReviewGroup               // 审核入群申请
	Action_LeaveGroup                // 退出群聊
)

func (d *DispatcherBody) Handle() {
	for work := range d.DisChan {
		if work == nil || work.ActionBody == nil {
			continue
		}
		var err error
		switch work.ActionBody.Action {
		case Action_Unknown:
		case Action_SendMsg:
			err = SendMessage(work)
		case Action_GetFriends:
		case Action_AddFriend:
		case Action_DeleteFriend:
		case Action_ReviewFriend:
		case Action_CreateGroup:
		default:
			continue
		}
		if err != nil {
			slog.Error("处理请求失败",
				"userID", work.Client.KKUId,
				"action", work.ActionBody.Action,
				"err", err,
			)
		}
	}
}

func HasHub(hubID string) bool {
	if dispatcher.Hubs[hubID] == nil {
		return false
	}
	return true
}

func AddHub(hub *Hub) {
	if hub != nil && hub.HubID != `` {
		dispatcher.Hubs[hub.HubID] = hub
	}
}

func HasClient(clientID string) bool {
	if dispatcher.Hubs[clientID] == nil {
		return false
	}
	return true
}

func AddClient(client *Client) {
	if client != nil && client.KKUId != `` {
		dispatcher.Clients[client.KKUId] = client
	}
}
