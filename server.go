package main

import (
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

type Server struct {
	Ip   string
	Port int

	OlineUserMap map[string]*User //在线用户表
	mpLock       sync.RWMutex     //在线用户表锁

	//广播的channel
	Messager chan string
}

// 创建一个server的接口
func NewServer(ip string, port int) *Server {
	server := &Server{
		Ip:           ip,
		Port:         port,
		OlineUserMap: make(map[string]*User),
		Messager:     make(chan string),
	}
	return server
}

// 监听Message广播信息channel的方法
func (this *Server) ListenMessager() {

	for {
		msg := <-this.Messager

		this.mpLock.Lock()
		for _, user := range this.OlineUserMap {
			user.C <- msg
		}
		this.mpLock.Unlock()
	}
}

// 广播信息的方法
func (this *Server) BroadCast(user *User, msg string) {
	sendMsg := "[" + user.Addr + "]" + user.Name + ":" + msg

	this.Messager <- sendMsg
}

// 业务
func (this *Server) Handler(conn net.Conn) {
	//当前连接的业务
	//fmt.Println("服务端连接成功")

	//用户上线，将用户加入到OnlineUserMap中
	user := NewUser(conn, this)

	//用户上线
	user.Online()

	isLive := make(chan bool) //判断用户是否活跃的channel

	//监听用户写入信息
	go func() {

		for {
			buff := make([]byte, 1024)

			n, err := conn.Read(buff)
			if n == 0 {
				user.Offline() //用户下线
				return
			}

			if err != nil && err != io.EOF { //读取越界
				fmt.Println("conn read err:", err)
				return
			}

			//读取用户信息
			msg := string(buff[:n-1])

			user.DoMessage(msg)

			//当前用户是活跃的
			isLive <- true
		}
	}()

	for {
		select {
		case <-isLive:
			//用户活跃
		case <-time.After(60 * time.Second):
			//已经超时

			user.SendMsg("您因超时已被踢")

			//关闭用户的信息channel
			close(user.C)

			//关闭用户的socket
			conn.Close()

			return
		}
	}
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

	//启动ListenMessager的goroutine
	go this.ListenMessager()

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
