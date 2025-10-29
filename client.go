package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

type User struct {
	Name     string `json:"name`
	Password int    `json:"password"`
}

func main() {

	//var user User

	var user = User{
		Name:     "ranjith",
		Password: 11,
	}

	bdata, err := json.Marshal(user)
	if err != nil {
		fmt.Printf("Failed to marshal\n")
	}

	res, err := http.Post("http://localhost:8888/login", "application/json", bytes.NewBuffer(bdata))
	if err != nil {
		fmt.Printf("failed to send POST request\n")
	}

	resbdata, err := ioutil.ReadAll(res.Body)

	fmt.Printf("resbdata----------->%v\n", string(resbdata))

}
