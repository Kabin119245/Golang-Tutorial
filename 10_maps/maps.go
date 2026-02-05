package main

import (
	"fmt"
	"maps"
)


func main() {
	m := make(map[string]string)

	m["name"] = "kabin"
	m["profession"] = "backend developer"

	fmt.Println(m["name"])


	person := map[string]string {"address" : "Kathmandu"}

	fmt.Println(person)

	map2 := map[string]string {"key1" : "value1", "key2" : "value2"}
	map3 := map[string]string {"key1" : "value1", "key2" : "value2"}

	v , ok := map2["key3"]

	if ok {
		fmt.Println("all ok",v)
	} else {
		fmt.Println("not ok")
	}

	fmt.Println(maps.Equal(map2 ,map3))

}
