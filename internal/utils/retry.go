package utils

import "time"

func Retry(attemps int, fn func() error, delay time.Duration) error {
	if attemps == 1 {
		return fn()
	}

	if err := fn(); err != nil {
		time.Sleep(delay)
		return Retry(attemps-1, fn, delay)
	}

	return nil
}
