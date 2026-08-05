package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

type Client struct {
	conn net.Conn
	name string
}

// 保存在线用户
var clients = make(map[net.Conn]*Client)

// 保护 clients
var mutex sync.Mutex

// 广播消息
var broadcast = make(chan string)

func main() {

	listener, err := net.Listen(
		"tcp",
		":8888",
	)

	if err != nil {
		fmt.Println("服务器启动失败:", err)
		return
	}

	defer listener.Close()
	fmt.Println("聊天室服务器启动成功:8888")
	// 开启广播协程
	go broadcastMessage()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		// 每个客户端一个协程
		go handleClient(conn)
	}
}

// 处理客户端
func handleClient(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	// 接收昵称
	name, err := reader.ReadString('\n')

	if err != nil {
		return
	}

	name = strings.TrimSpace(name)
	client := &Client{
		conn: conn,
		name: name,
	}

	// 添加用户
	mutex.Lock()
	clients[conn] = client
	mutex.Unlock()

	// 通知所有人
	broadcast <- fmt.Sprintf(
		"【系统】%s 加入聊天室\n",
		name,
	)

	// 不断读取消息
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			// 删除用户
			mutex.Lock()
			delete(clients, conn)
			mutex.Unlock()
			broadcast <- fmt.Sprintf(
				"【系统】%s 离开聊天室\n",
				name,
			)
			return
		}
		msg = strings.TrimSpace(msg)
		broadcast <- fmt.Sprintf(
			"%s: %s\n",
			name,
			msg,
		)
	}
}

// 广播消息
func broadcastMessage() {
	for msg := range broadcast {
		mutex.Lock()
		for _, client := range clients {
			client.conn.Write(
				[]byte(msg),
			)
		}
		mutex.Unlock()
	}
}
