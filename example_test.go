package root_test

import (
	"fmt"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/testsupport"
)

func ExampleRootFile() {
	host := testsupport.Ubuntu()
	settings := root.RootFile("/etc/webapp.conf", "mode=dev\n")

	pending, message, err := settings.Inspect(host)
	if err != nil {
		panic(err)
	}
	fmt.Println(pending, message)
	// Output: true Create /etc/webapp.conf (root:root 0644).
}
