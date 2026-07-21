package facade4brandius

import "fmt"

// Populate prints the bundled automotive maker data. It is retained for
// compatibility with the legacy reference-data bootstrap path.
func Populate() {
	for _, maker := range autoMakers {
		fmt.Println(maker.Title)
	}
}
