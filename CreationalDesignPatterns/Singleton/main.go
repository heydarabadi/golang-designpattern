package main

import (
	"fmt"
	"sync"
)

type database struct {
	conn string
	once sync.Once
}

var (
	dbInstance *database
	once       sync.Once
)

func GetDatabase() *database {
	once.Do(func() {
		dbInstance = &database{
			conn: "root:123456@tcp(127.0.0.1:3306)/test?charset=utf8",
		}
	})

	return dbInstance
}

func main() {
	db1 := GetDatabase()
	db2 := GetDatabase()

	fmt.Println(db1.conn)
	fmt.Println(db2.conn)

	fmt.Println(db1 == db2)

}
