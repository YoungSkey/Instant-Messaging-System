package main

import "net"

type User struct {
	Name string
	Addr string
	C    chan string
	conn net.Conn
	server	*Server
}

// 创建一个用户
func NewUser(conn net.Conn, server *Server) *User {

	//获取IP地址
	addr := conn.RemoteAddr().String()

	user := &User{
		Name: addr,
		Addr: addr,
		C:    make(chan string),
		conn: conn,

		server: server,
	}

	//启动user channel监听
	go user.ListenMessage()

	return user
}

//用户上线
func (this *User)Online(){
	//用户上线
	this.server.mpLock.Lock()
	this.server.OlineUserMap[this.Name] = this
	this.server.mpLock.Unlock()

	//广播用户上线的信息
	this.server.BroadCast(this, "已上线")
}

//用户下线
func (this *User)Offline(){
	//用户上线
	this.server.mpLock.Lock()
	delete(this.server.OlineUserMap,this.Name)
	this.server.mpLock.Unlock()

	//广播用户上线的信息
	this.server.BroadCast(this, "已下线")
}

func (this *User)DoMessage(msg string){
	this.server.BroadCast(this, msg)
}

func (this *User) ListenMessage() {
	for {
		msg := <-this.C

		this.conn.Write([]byte(msg + "\n"))
	}
}
