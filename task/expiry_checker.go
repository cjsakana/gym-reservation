package task

// TODO 还没使用service

func ExpiryChecker() error {
	return reservationService.Expiry()
}
