package main

import (
	"flag"
	"fmt"
	"io"
	"net"
)

type Client struct {
	ServerIp   string
	ServerPort int
	Name       string
	conn       net.Conn
	flag       int
	connect    chan bool
}

func NewClient(serverip string, serverport int) *Client {
	//创建客户端
	client := &Client{
		ServerIp:   serverip,
		ServerPort: serverport,
		flag:       0,
		connect:    make(chan bool),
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

// 打印菜单并让用户进行选择
func (this *Client) menu() bool {

	var flag int
	fmt.Println("1.公聊模式")
	fmt.Println("2.私聊模式")
	fmt.Println("3.更新用户名")
	fmt.Println("-1.退出")

	fmt.Scanln(&flag)

	if flag >= -1 && flag < 4 {
		this.flag = flag
		return true
	} else {
		fmt.Println(">>>>>请输入合法范围内的数字<<<<<")
		return false
	}
}

// 处理server回应的消息，直接显示到标准输出
func (this *Client) DealResponse() {
	//io.Copy(os.Stdout, this.conn)
	for {
		buf := make([]byte, 1024)

		_, err := this.conn.Read(buf)
		if err != nil {
			if err == io.EOF {
				fmt.Println(string(buf))
			} else {
				fmt.Println("conn.Read err:", err)
			}
			this.connect <- true
			return
		}

		fmt.Println(string(buf))
	}
}

// 1.公聊模式接口
func (this *Client) publicChat() {
	//接收用户信息
	var chatMsg string

	//发送信息给服务端
	for chatMsg != "exit" {

		if len(chatMsg) != 0 {
			sendMsg := chatMsg + "\n"
			_, err := this.conn.Write([]byte(sendMsg))
			if err != nil {
				fmt.Println("conn.Write err:", err)
				break
			}
		}

		fmt.Println(">>>>>请输入聊天内容，exit退出：")
		fmt.Scanln(&chatMsg)
	}
}

// 2.私聊模式接口
func (this *Client) selectUser() { //查询当前在线用户
	msg := "onlineuser\n"

	_, err := this.conn.Write([]byte(msg))
	if err != nil {
		fmt.Println("conn.Write err:", err)
		return
	}

}

func (this *Client) privateChat() {
	var remoteuser string
	var chatMsg string

	this.selectUser()
	fmt.Println(">>>>>请输入聊天对象[用户名]，exit退出：")
	fmt.Scanln(&remoteuser)

	//发送信息给服务端
	for remoteuser != "exit" {

		for chatMsg != "exit" {
			if len(chatMsg) != 0 {
				sendMsg := "to|" + remoteuser + "|" + chatMsg + "\n"
				_, err := this.conn.Write([]byte(sendMsg))
				if err != nil {
					fmt.Println("conn.Write err:", err)
					break
				}
			}

			fmt.Println(">>>>>请输入聊天内容，exit退出：")
			fmt.Scanln(&chatMsg)
		}

		this.selectUser()
		fmt.Println(">>>>>请输入聊天对象[用户名]，exit退出：")
		fmt.Scanln(&remoteuser)
		chatMsg = "" //重置chatMsg
	}

}

// 3.更新用户名接口
func (this *Client) updateName() bool {
	fmt.Println(">>>>>请输入用户名：")
	fmt.Scanln(&this.Name)

	sendMsg := "rename|" + this.Name + "\n"

	_, err := this.conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("conn.Write err:", err)
		return false
	}

	return true
}

// 处理用户选择的模式
func (this *Client) Run() {
	for this.flag != -1 {
		for this.menu() != true {
		}

		//根据用户选择处理不同业务
		switch this.flag {
		case 1:
			//公聊模式
			this.publicChat()
		case 2:
			//私聊模式
			this.privateChat()
		case 3:
			//更新用户名
			this.updateName()
		}
	}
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

	go client.DealResponse()

	fmt.Println(">>>>>连接服务器成功...")

	go func() {
		client.Run()
		client.connect <- true
	}()

	<-client.connect
}
