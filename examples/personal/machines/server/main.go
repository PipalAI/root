package main

import (
	"example.com/personal/components/workspace"
	"github.com/PipalAI/root"
	"github.com/PipalAI/root/recipes/usermanager"
)

func main() {
	root.MainForMachine("server", workspace.Component, usermanager.Component)
}
