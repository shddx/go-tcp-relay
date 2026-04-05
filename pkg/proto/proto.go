package proto

const (
	MsgIdentity byte = 0x01
	MsgList     byte = 0x02
	MsgRelay    byte = 0x03

	MaxMessageSize uint32 = 1024 * 1024
	MaxIdsAmount   uint8  = 255
)
