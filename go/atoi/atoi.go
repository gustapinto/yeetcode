package main

import "fmt"

func myAtoi(s string) int {
	const (
		MAX_INT_32 = 2147483647
		MIN_INT_32 = -2147483648
	)

	sign := ""
	numeric := []rune{}
	for _, c := range s {
		isEmpty := len(numeric) == 0
		isSignEmpty := sign == ""

		if c == ' ' {
			if !isSignEmpty {
				break
			}

			if isEmpty {
				continue
			}
		}

		if (c == '-' || c == '+') && isEmpty && isSignEmpty {
			sign = string(c)
			continue
		}

		if c >= '0' && c <= '9' {
			numeric = append(numeric, c)
			continue
		}

		fmt.Println("zaz")

		break
	}

	if len(numeric) == 0 {
		return 0
	}

	value := 0
	modifier := 1
	if sign == "-" {
		modifier = -1
	}

	for _, c := range numeric {
		value = (int(c) - '0') + (value * 10)

		if (value * modifier) >= MAX_INT_32 {
			return MAX_INT_32
		}

		if (value * modifier) <= MIN_INT_32 {
			return MIN_INT_32
		}
	}

	return value * modifier
}

func main() {
	fmt.Println(myAtoi("42"))
	fmt.Println(myAtoi("   -042"))
	fmt.Println(myAtoi("1337c0d3"))
	fmt.Println(myAtoi("0-1"))
	fmt.Println(myAtoi("words and 987"))
	fmt.Println(myAtoi("-91283472332"))
	fmt.Println(myAtoi("+1"))
	fmt.Println(myAtoi("  +  413"))
}
