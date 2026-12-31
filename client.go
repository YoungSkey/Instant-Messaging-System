package main

import (
	"flag"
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

var serverip string
var serverport int

// ./client -ip -port
func init() {
	flag.StringVar(&serverip, "ip", "172.20.44.185", "设置服务器IP地址（默认为172.20.44.185）")
	flag.IntVar(&serverport, "port", 5050, "设置服务器端口（默认为5050）")
}

func main() {
	//命令行解析
	flag.Parse()

	client := NewClient(serverip, serverport)
	if client == nil {
		fmt.Println(">>>>>连接服务器失败...")
		return
	}

	fmt.Println(">>>>>连接服务器成功...")

	select {}
}
