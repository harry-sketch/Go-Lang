package main

import (
	"fmt"
	"os"
)

func main() {

	// file, err := os.Open("example.txt")

	// if err != nil {
	// 	panic(err)
	// }

	// fileInfo, err := file.Stat()

	// if err != nil {
	// 	panic(err)
	// }

	// fmt.Println(fileInfo.Name())
	// fmt.Println(fileInfo.Size())
	// fmt.Println(fileInfo.Mode())
	// fmt.Println(fileInfo.ModTime())

	// Read File

	// file, err := os.Open("example.txt")

	// if err != nil {
	// 	panic(err)
	// }

	// defer file.Close()

	// fileInfo, err := file.Stat()

	// if err != nil {
	// 	panic(err)
	// }

	// buffer := make([]byte, fileInfo.Size())

	// n, err := file.Read(buffer)

	// if err != nil {
	// 	panic(err)
	// }

	// for i := 0; i < len(buffer); i++ {

	// 	println("File", n, string(buffer[i]))
	// }

	// Create File

	// f, err := os.Create("example2.txt")

	// if err != nil {
	// 	panic(err)
	// }

	// defer f.Close()

	// f.WriteString("Hello There")

	// Handling Two Files

	// sourceFile, err := os.Open("example.txt")

	// if err != nil {
	// 	panic(err)
	// }

	// defer sourceFile.Close()

	// destFile, err := os.Create("example2.txt")

	// if err != nil {
	// 	panic(err)
	// }

	// defer destFile.Close()

	// reader := bufio.NewReader(sourceFile)
	// writer := bufio.NewWriter(destFile)

	// for {
	// 	b, err := reader.ReadByte()

	// 	if err != nil {
	// 		if err.Error() == "EOF" {
	// 			panic(err)
	// 		}

	// 		break
	// 	}

	// 	e := writer.WriteByte(b)

	// 	if e != nil {
	// 		panic(e)
	// 	}
	// }

	// writer.Flush()

	// fmt.Println("successfully")

	// delete a file

	sourceFile, err := os.Open("example.txt")

	if err != nil {
		panic(err)
	}

	defer sourceFile.Close()

	e := os.Remove("example.txt")

	if e != nil {
		panic(e)
	}

	fmt.Println("Deletion Successfull")

}
