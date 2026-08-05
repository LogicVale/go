package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial(
		"tcp",
		"127.0.0.1:8888",
	)
	if err != nil {
		fmt.Println(
			"连接服务器失败:",
			err,
		)
		return
	}

	defer conn.Close()
	reader := bufio.NewReader(os.Stdin)
	// 输入昵称
	fmt.Print("请输入昵称:")
	name, _ := reader.ReadString('\n')
	// 发送昵称
	conn.Write(
		[]byte(name),
	)
	// 开启接收消息协程

	go receiveMessage(conn)

	// 主线程发送消息

	for {
		msg, _ := reader.ReadString('\n')
		conn.Write(
			[]byte(msg),
		)
	}

}

// 接收服务器消息

func receiveMessage(conn net.Conn) {

	reader := bufio.NewReader(conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println(
				"服务器断开连接",
			)
			os.Exit(0)
		}
		fmt.Print(msg)
	}
}
