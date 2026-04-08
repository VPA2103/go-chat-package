package chat

type Repository interface {
	EnsureRoom(roomID uint, userID uint) error
	SaveMessage(roomID uint, senderID uint, content string) error
}
