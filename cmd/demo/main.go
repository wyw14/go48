package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go48/option"
	"example.com/go48/resolver"
)

func main() {
	v := option.ConfigEntry{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := resolver.Process(context.Background(), []option.ConfigEntry{v}, func(got option.ConfigEntry) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
