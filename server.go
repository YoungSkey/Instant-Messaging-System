package main

import (
	"fmt"
	"net"
)

type Server struct {
	Ip   string
	Port int
}

// 创建一个server的接口
func NewServer(ip string, port int) *Server {
	server := &Server{
		Ip:   ip,
		Port: port,
	}
	return server
}

func (this *Server) Handler(conn net.Conn) {
	fmt.Println("服务端连接成功")
}

// 启动server接口
func (this *Server) Start() {

	//socket listen
	lisener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", this.Ip, this.Port))
	if err != nil {
		fmt.Println("net.lisent err:", err)
		return
	}

	//close listen socket
	defer lisener.Close()

	//accept
	for {
		conn, err := lisener.Accept()
		if err != nil {
			fmt.Println("accept err:", err)
			continue
		}

		//do handler
		go this.Handler(conn)
	}
}
