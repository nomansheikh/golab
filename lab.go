package main

import (
	"errors"
	"fmt"
)

func vars() {
	var name string = "John Doe"
	const age = 32

	fmt.Printf("Hi %s and age: %d", name, age)
}

func cond() {
	nums := []int{1, 2, 3}
	nums = append(nums, 4)

	ages := map[string]int{"John": 32}
	ages["Jane"] = 25

	if a, ok := ages["Jane"]; ok {
		fmt.Printf("Jane's age is: %d", a)
	}

	if b, ok := ages["Mark"]; !ok {
		fmt.Println("Not found in ages", b)
	}

	john := User{Name: "John", Age: 32}
	fmt.Println(john)
}

func sum(a, b int) int {
	return a + b
}

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("can't divide by zero")
	}

	return a / b, nil
}

func flow() {
	for i := 0; i < 4; i++ {
		fmt.Println(i)
	}
	for i := range 4 {
		fmt.Println(i)
	}
}

func (u User) greeting() string { return "Hi, " + u.Name }
func (u *User) rename(n string) { u.Name = n }

type User struct {
	Name string
	Age  int
}
