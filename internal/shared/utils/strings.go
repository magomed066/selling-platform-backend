package utils

import "strconv"

func ConvertStrToInt(str string) (int64, error) {
	val, err := strconv.Atoi(str)
	if err != nil {
		return 0, err
	}

	return int64(val), nil
}
