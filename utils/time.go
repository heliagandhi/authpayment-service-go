package utils

import "time"

var JakartaLocation *time.Location

func init() {

	loc, err :=
		time.LoadLocation("Asia/Jakarta")

	if err != nil {

		JakartaLocation = time.UTC
		return
	}

	JakartaLocation = loc
}