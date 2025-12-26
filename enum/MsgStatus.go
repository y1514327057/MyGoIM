package enum

type MessageStauts int

const (
	//消息刚发送 还没有入库
	MsgStatusInit MessageStauts = iota
	//服务端收到了消息  持久化成功
	MsgStatusSaved
	//消息发送成功
	MsgStatusDelivered
	//接收端客户端已读消息
	MsgStatusRead
)
