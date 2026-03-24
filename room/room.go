package room

import (
	"fmt"
	"hash/fnv"
)

// GeneratePrivateRoomID trả về room id deterministic cho 2 user
func GeneratePrivateRoomID(user1, user2 uint) uint {
	if user1 > user2 {
		user1, user2 = user2, user1
	}

	h := fnv.New32a()
	h.Write([]byte(fmt.Sprintf("%d:%d", user1, user2)))
	return uint(h.Sum32())
}
