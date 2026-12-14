package main

import (
	"example.com/personal/components/workspace"
	"github.com/PipalAI/root"
	"github.com/PipalAI/root/recipes/usermanager"
)

func main() {
	root.Main(workspace.Component, usermanager.Component)
}
