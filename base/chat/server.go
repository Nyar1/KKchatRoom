package chat

import (
	"KKchatRoom/configResources"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"log/slog"
	"net"
	"net/http"
	"time"
)

var TestUserMap map[string]string

// Start 启动客户端管理器，注册路由并监听 HTTP 服务。
func Start() {
	//demo
	TestUserMap = make(map[string]string)
	//初始化服务所需
	InitDispatcher()
	//配置路由
	mux := GetMux()
	config, err := configResources.LoadConfig("?")
	if err != nil {
		slog.Error("Start err:", "tools.LoadConfig(", err.Error())
		return
	}
	listener, err := net.Listen("tcp", config.IP)
	if err != nil {
		slog.Error("监听失败", "err", err)
		return
	}
	slog.Info("服务监听成功", "addr", listener.Addr().String())
	//启动服务
	err = http.Serve(listener, mux)
	if err != nil {
		slog.Error("Start err", "http.Serve err", err.Error())
		return
	}
}

// hello 返回固定的问候文本，供接口连通性测试使用。
func hello(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("hello world"))
	if err != nil {
		slog.Error(fmt.Sprintf("write hello err:%v", err))
	}
}

// wjsm 根据请求中的 qqid 参数返回对应的姓名文本。
func wjsm(w http.ResponseWriter, r *http.Request) {
	qqid := r.URL.Query().Get("qqid")
	if qqid == "173930040" {
		_, err := w.Write([]byte("我叫金宇彤"))
		if err != nil {
			slog.Error(fmt.Sprintf("write hello err:%v", err))
		}
	}
}

// HandleConnection 将 HTTP 请求升级为 WebSocket，注册客户端并启动消息收发。
func HandleConnection(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error(err.Error())
		return
	}
	ip, port, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		slog.Error("解析客户端地址失败", "err", err)
		return
	}
	slog.Info("客户端连接", "ip", ip, "port", port)
	client := NewClient(conn, r)
	if client == nil { // todo demo
		slog.Error("创建客户端失败，在线人数已满")

		conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(
				websocket.CloseInternalServerErr,
				"创建客户端失败",
			),
			time.Now().Add(writeWait),
		)

		conn.Close()
		return
	}
	//加入处理器的在线用户列表
	AddClient(client)
	//client.hub.register <- client
	go client.writePump()
	go client.readPump()

	message, _ := json.Marshal(struct {
		Type     string `json:"type"`
		UserId   string `json:"userId"`
		Nickname string `json:"nickname"`
	}{"identity",
		client.KKUId,
		client.KKcrName})
	client.conn.WriteMessage(websocket.TextMessage, message)
}
