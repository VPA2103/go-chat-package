package chat

type PubSub interface {
	Publish(channel string, data []byte) error
}
