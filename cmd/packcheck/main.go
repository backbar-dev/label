// Command packcheck checks a pack module against the brand pack contract
// (CONTRACT.md) and prints each problem with what to change. Run it from
// the pack module's root, at the vps-site-brands version its go.mod
// requires:
//
//	go run github.com/backbar-dev/label/cmd/packcheck .
package main

import (
	"fmt"
	"os"

	"github.com/backbar-dev/label/contract"
)

func main() {
	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	problems := contract.Module(os.DirFS(dir))
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p)
	}
	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "\n%d problem(s). The pack does not meet the brand pack contract (version %d); CONTRACT.md in vps-site-brands explains each rule.\n", len(problems), contract.Version)
		os.Exit(1)
	}
	names, _ := contract.Names(os.DirFS(dir))
	fmt.Printf("The pack module meets the brand pack contract (version %d): %v\n", contract.Version, names)
}
