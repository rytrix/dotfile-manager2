package main

import "fmt"

import "github.com/rytrix/dotfile-manager2/parser"
import "github.com/rytrix/dotfile-manager2/utils"

/* 	TODO:
	CLI interface

	Profile List

	Implement deploy
	Implement undeploy

	Store config.old
*/
func main() {
	config, err := parser.Load("test")
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	err = parser.Save(config, "test_out")
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	err = utils.Symlink("test", "test2", true)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
}
