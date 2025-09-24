package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Introduzca el numero de casos: ")
	var c int
	fmt.Scanln(&c)

	for i := 0; i < c; i++ {
		fmt.Println("Introduzca segundos tendrá en su cumpleaños: ")
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		age, eror := strconv.ParseInt(scanner.Text(), 10, 64)
		if eror == nil {
			t := strings.Count(strconv.FormatInt(age%31540000, 2), "1")
			fmt.Println(t)
		}
	}

}
