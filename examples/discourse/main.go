// Command pipal-root adds rootless Docker setup and the Discourse dv CLI.
package main

import (
	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/recipes/discoursedev"
	"github.com/PipalAI/pipal-root/recipes/rootlessdocker"
	"github.com/PipalAI/pipal-root/recipes/usermanager"
)

var recipes = []func(root.Config) root.Component{
	usermanager.Component,
	rootlessdocker.Component,
	discoursedev.Component,
}

func main() {
	root.Main(recipes...)
}
