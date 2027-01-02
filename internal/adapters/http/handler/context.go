package handler

type HandlerContext interface {
	Get(any) (any, bool)
}

func getUserID(c HandlerContext) (int, bool) {
	value, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	userID, ok := value.(int)
	return userID, ok
}
