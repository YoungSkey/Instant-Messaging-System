package main

func main() {
	tcpserver := NewServer("172.20.44.185", 5050)

	tcpserver.Start()
}
