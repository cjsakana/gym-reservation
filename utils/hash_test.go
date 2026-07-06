package utils

import "testing"

func Test(t *testing.T) {
	c := BcryptHash("123456")
	t.Log(c)
	b := BcryptCheck("123456", c)
	t.Log(b)
}
