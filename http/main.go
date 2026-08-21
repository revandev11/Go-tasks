package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)
 type logWrite struct{}
func main() {
	resp, err := http.Get("https://www.instagram.com")
	

	if err!=nil{
		fmt.Println(err)
		os.Exit(1)
	}
lw:=logWrite{}
io.Copy(lw,resp.Body)
}
func (logWrite)Write(bs []byte) (int, error){
	fmt.Println(string(bs))
	fmt.Println("we got bytes:",len(bs))
	return len(bs),nil
}