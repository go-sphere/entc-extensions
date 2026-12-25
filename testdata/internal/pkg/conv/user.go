package conv

import (
	"time"

	"github.com/google/uuid"
)

func ToEntUserBirthday(v int64) time.Time {
	return time.Unix(v, 0)
}

// ToEntUUID returns the zero UUID for an invalid v. A bind converter cannot
// return an error, so a service validates the request first.
func ToEntUUID(v string) uuid.UUID {
	id, err := uuid.Parse(v)
	if err != nil {
		return uuid.Nil
	}
	return id
}
