package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// Day 1 - Part 1
func solve11(input []string) {
	ans := 0
	cr := 50
	for _, val := range input {
		actualValue, _ := strconv.Atoi(val[1:])
		if val[0] == 'L' {
			cr += (100 - actualValue)
		} else {
			cr += actualValue
		}
		cr += 100
		cr %= 100
		if cr == 0 {
			ans++
		}
	}
	fmt.Println("Ans: ", ans)
}

// Day 1 - Part 2
func solve12(input []string) {
	ans := 0
	cr := 50
	for _, val := range input {
		cr %= 100
		cr += 100
		actualValue, _ := strconv.Atoi(val[1:])
		if val[0] == 'L' {
			for range actualValue {
				cr--
				if cr%100 == 0 {
					ans++
				}
			}
			continue
		}
		for range actualValue {
			cr++
			if cr%100 == 0 {
				ans++
			}
		}
	}
	fmt.Println("Ans: ", ans)
}

func main() {
	input := []string{}
	fi, err := os.Open("./input.txt")
	if err != nil {
		panic(err)
	}
	defer fi.Close()
	scanner := bufio.NewScanner(fi)
	for scanner.Scan() {
		input = append(input, scanner.Text())
	}
	solve112(input)
}
