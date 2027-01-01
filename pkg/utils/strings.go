package utils

import "crypto/rand"

func GetRandomIdentifier() string {
	tableName := rand.Text()

	for idx, ch := range tableName {
		if ch > '9' || ch < '0' {
			return tableName[idx:]
		}
	}

	return GetRandomIdentifier()
}
