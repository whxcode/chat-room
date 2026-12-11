package model

type MessgPlayload struct {
	UserID   string
	UserName string
	Msg      string
}

func NewMessgPlayload(userID, userName, msg string) MessgPlayload {
	return MessgPlayload{
		UserID:   userID,
		UserName: userName,
		Msg:      msg,
	}
}
