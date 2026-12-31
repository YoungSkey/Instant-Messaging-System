package main

import (
	"fmt"
	"net"
)

type Client struct {
	ServerIp   string
	ServerPort int
	Name       string
	conn       net.Conn
}

func NewClient(serverip string, serverport int) *Client {
	//创建客户端
	client := &Client{
		ServerIp:   serverip,
		ServerPort: serverport,
	}

	//连接server
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", serverip, serverport))
	if err != nil {
		fmt.Println("net.Dial err:", err)
		return nil
	}

	//返回对象
	client.conn = conn
	return client
}

func main() {
	client := NewClient("172.20.44.185", 5050)
	if client == nil {
		fmt.Println(">>>>>连接服务器失败...")
		return
	}

	fmt.Println(">>>>>连接服务器成功...")

	select {}
}
