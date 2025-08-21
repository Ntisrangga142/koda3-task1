package minitask

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

func FileReader(pathFile string) (string, error) {
	var file1 *os.File
	defer file1.Close()
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()
	file, err := os.Open(pathFile)

	file1 = file

	if err != nil {
		return "", errors.New("file tidak bisa dibuka")
	}
	fmt.Println(file)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return "", nil
}
