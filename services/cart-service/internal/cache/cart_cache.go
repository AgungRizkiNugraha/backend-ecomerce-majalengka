package cache

import (
	"cart-service/internal/config"
	"encoding/json"
	"fmt"
	"time"
)

func GetCart(userID uint, dest interface{}) bool {

	key := fmt.Sprintf("cart:%d", userID)

	val, err := config.RDB.Get(config.Ctx(), key).Result()

	if err != nil {

		return false
	}

	json.Unmarshal([]byte(val), dest)

	return true
}

func SaveCart(userID uint, value interface{}) error {

	key := fmt.Sprintf("cart:%d", userID)

	data, _ := json.Marshal(value)

	return config.RDB.Set(

		config.Ctx(),

		key,

		data,

		30*time.Minute,
	).Err()
}

func DeleteCart(userID uint) {

	key := fmt.Sprintf("cart:%d", userID)

	config.RDB.Del(config.Ctx(), key)
}
