package utils

import "time"

var Colombo *time.Location

func init() {
	var err error
	Colombo, err = time.LoadLocation("Asia/Colombo")
	if err != nil {
		panic(err)
	}
}
