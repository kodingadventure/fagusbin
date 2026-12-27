package fagusbin_test

import (
	"fmt"
	"log"

	"github.com/kodingadventure/fagusbin"
)

func ExamplePath() {
	path, err := fagusbin.Path()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(path)
}
