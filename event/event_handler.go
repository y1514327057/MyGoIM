package event

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/enum"
	"fmt"
	"log"
)

// 回调工厂类似
func RefreshHandler(hub *imhub.HubManage) Handler {
	return func(ev Event) {
		fmt.Println("RefreshHandler Start...")
		messages, ok := ev.Data.([]imhub.Message)
		if !ok {
			log.Printf("[RefreshHandler] 类型断言失败: 期望 []imhub.Message, 实际得到 %T", ev.Data)
			return
		}
		log.Printf("[RefreshHandler] 准备处理 %d 条已读回执", len(messages))
		for _, msg := range messages {
			ack := &imhub.AckMessage{
				Type:        "ack",
				MsgId:       msg.MsgId,
				ClientMsgId: msg.ClientMsgId,
				From:        msg.From, //消息的发送者
				To:          msg.To,   //消息的接收者
				MsgStatus:   enum.MsgStatusRead,
			}
			select {
			case hub.Ack <- ack:
			default:
				log.Printf("ACK4 Loss In RefreshHandler")
			}
		}
	}
}
