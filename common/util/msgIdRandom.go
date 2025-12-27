package util

import (
	"github.com/bwmarrin/snowflake"
)

func GenerateMsgId() int64 {
	//node is the process ID
	node, _ := snowflake.NewNode(1)
	return node.Generate().Int64()
}
