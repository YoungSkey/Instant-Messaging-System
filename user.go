package main

import (
	"net"
	"strings"
)

type User struct {
	Name   string
	Addr   string
	C      chan string
	conn   net.Conn //服务端端侧连接
	server *Server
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

// 用户上线
func (this *User) Online() {
	//用户上线
	this.server.mpLock.Lock()
	this.server.OlineUserMap[this.Name] = this
	this.server.mpLock.Unlock()

	//广播用户上线的信息
	this.server.BroadCast(this, "已上线")
}

// 用户下线
func (this *User) Offline() {
	//用户上线
	this.server.mpLock.Lock()
	delete(this.server.OlineUserMap, this.Name)
	this.server.mpLock.Unlock()

	//广播用户上线的信息
	this.server.BroadCast(this, "已下线")
}

// 发送信息
func (this *User) SendMsg(msg string) {
	this.conn.Write([]byte(msg + "\n"))
}

// 处理用户信息
func (this *User) DoMessage(msg string) {

	if msg == "onlineuser" {
		this.server.mpLock.Lock()
		for _, user := range this.server.OlineUserMap {
			if user == this {
				continue
			}
			onlinmsg := "[" + user.Addr + "]" + user.Name + ":" + "在线"
			this.SendMsg(onlinmsg)
		}
		this.server.mpLock.Unlock()
	} else if len(msg) > 7 && msg[:7] == "rename|" {
		//消息格式：rename|张三
		newname := strings.Split(msg, "|")[1]

		_, ok := this.server.OlineUserMap[newname]
		if ok {
			this.SendMsg("当前用户名已经被使用")
		} else {
			this.server.mpLock.Lock()
			delete(this.server.OlineUserMap, this.Name)
			this.server.OlineUserMap[newname] = this
			this.server.mpLock.Unlock()

			this.Name = newname
			this.SendMsg("您已经更新用户名" + newname)
		}
	} else if len(msg) > 3 && msg[:3] == "to|" {
		//消息协议：“to|touser|message”

		//1.获取用户名
		username := strings.Split(msg, "|")[1]
		if username == "" {
			this.SendMsg("消息格式不正确，请使用“to|用户名|消息”格式")
			return
		}

		//2.获取用户名对应的user
		touser, ok := this.server.OlineUserMap[username]
		if !ok {
			this.SendMsg("当前" + username + "用户不存在")
			return
		}

		//3.发送信息
		content := strings.Split(msg, "|")[2]
		if content == "" {
			this.SendMsg("无消息内容，请重发")
			return
		}
		touser.SendMsg(this.Name + ":" + content)

	} else {
		this.server.BroadCast(this, msg)
	}
}

func (this *User) ListenMessage() {
	for {
		msg := <-this.C

		this.SendMsg(msg)
	}
}
