package main

import (
	"fmt"
	"time"
)

type address struct {
	city string
	country string
}

type user struct{
	id string
	name string
	phone string
	status string
	createdAt time.Time
	address address
}

func newUser (id string, name string, phone string, status string, address address) *user{
		newUser := user {
		id: id,
		name: name,
		phone: phone,
		status: status,
		createdAt: time.Now(),
		address: address,
	}

	return &newUser
}

func (u *user) changeUserStatus (status string) {
	u.status = status	
}

func (u user) getUsePhone () string{
	return u.phone	
}



func main() {

	// newUser := user {
	// 	id: "1",
	// 	name: "Kabin Giri",
	// 	phone: "+9779810184310",
	// 	status: "registered",
	// 	createdAt: time.Now(),
	// }

	newUser2 := newUser("2", "Kanchan Dhamala" , "+9779810184310", "registered" , address{"Kathmandu", "Nepal"});

	 newUser2.changeUserStatus("blocked")

	fmt.Println(newUser2.getUsePhone())


	// fmt.Println(newUser)
	fmt.Println(*newUser2)
}