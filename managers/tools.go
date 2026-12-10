package managers

import (
	"github.com/gosimple/slug"
	"github.com/kayprogrammer/socialnet-v4/ent"
	"github.com/kayprogrammer/socialnet-v4/ent/user"
	"github.com/kayprogrammer/socialnet-v4/utils"
)

func UsernameGenerator(db *ent.Client, firstName string, lastName string, userName *string) string {
	uniqueUsername := slug.Make(firstName + " " + lastName)
	if userName != nil {
		uniqueUsername = *userName
	}

	for attempts := 0; attempts < 10; attempts++ {
		exists, err := db.User.Query().Where(user.Username(uniqueUsername)).Exist(Ctx)
		if err != nil {
			return uniqueUsername
		}
		if !exists {
			return uniqueUsername
		}
		uniqueUsername = uniqueUsername + "-" + utils.GetRandomString(6)
	}
	return uniqueUsername
}
