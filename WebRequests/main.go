package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

/*
In golang you can handle the web requests using the built-in 'net/http' package. It allows you to build web servers,
create APIs, receive HTTP requests and send responses without needing an external framework.
*/

// provides http client and server implementations

const url = "https://www.google.com/ "

func main() {
	fmt.Println("Web requests!")
	// make an http request
	res, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer fmt.Printf("response if of type: %T\n", res)
	// close the connection,

	// read the response, majority of reading is done by the ioutil
	databytes, err := ioutil.ReadAll(res.Body)
	if err != nil {
		panic(err)
	}
	// the
	content := string(databytes)
	fmt.Println(content)
	res.Body.Close()
}