package chat

import "strconv"

type Service struct {
	repo   Repository
	pubsub PubSub
}

func NewService(repo Repository, pubsub PubSub) *Service {
	return &Service{
		repo:   repo,
		pubsub: pubsub,
	}
}

func (s *Service) HandleMessage(userID uint, roomID uint, content string) ([]byte, error) {
	// đảm bảo room tồn tại
	if err := s.repo.EnsureRoom(roomID, userID); err != nil {
		return nil, err
	}

	// lưu DB
	if err := s.repo.SaveMessage(roomID, userID, content); err != nil {
		return nil, err
	}

	// build message
	data := BuildChatMessage(userID, roomID, content)

	// publish redis
	channel := "chat:" + strconv.FormatUint(uint64(roomID), 10)
	if s.pubsub != nil {
		_ = s.pubsub.Publish(channel, data)
	}

	return data, nil
}
