package model

type MessageType uint8

const (
	UserJoin MessageType = iota
	UserLeave
	UserMessage
)

type MessgPlayload struct {
	// 消息类型
	Type     MessageType
	UserID   string
	UserName string
	Msg      string
}

func NewUserJonMessage(userID, userName, msg string) MessgPlayload {
	return MessgPlayload{
		Type:     UserJoin,
		UserID:   userID,
		UserName: userName,
		Msg:      msg,
	}
}

func NewUserLeaveMessage(userID, userName, msg string) MessgPlayload {
	return MessgPlayload{
		Type:     UserLeave,
		UserID:   userID,
		UserName: userName,
		Msg:      msg,
	}
}

func NewUserMessage(userID, userName, msg string) MessgPlayload {
	return MessgPlayload{
		Type:     UserMessage,
		UserID:   userID,
		UserName: userName,
		Msg:      msg,
	}
}
