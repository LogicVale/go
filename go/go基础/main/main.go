package main

import (
	"fmt"
	"net"
)

func main() {
	listener,err := net.Listen("tcp",":8080")
	if err!= nil{
		fmt.Println(err)
	}
	conn,err := listener.Accept()
	if err!= nil{
		fmt.Println(err)
	}
	defer conn.Close()
}
