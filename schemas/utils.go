package schemas

import (
	"github.com/kayprogrammer/socialnet-v4/ent"
)

func ConvertUsers(users []*ent.User) []*UserDataSchema {
	convertedUsers := make([]*UserDataSchema, 0, len(users))
	for _, user := range users {
		convertedUser := UserDataSchema{}.Init(user)
		convertedUsers = append(convertedUsers, &convertedUser)
	}
	return convertedUsers
}