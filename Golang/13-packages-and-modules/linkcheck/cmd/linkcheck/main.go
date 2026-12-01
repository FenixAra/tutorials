package main

import (
	"fmt"
	"os"

	"example.com/linkcheck/internal/normalize"
	"example.com/linkcheck/slug"
	"golang.org/x/mod/semver"
)

func main() {
	u, err := normalize.URL(" HTTPS://Example.COM/Docs/ ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(u)
	fmt.Println(slug.Make("Golang Tutorial 13: Packages and modules"))

	versions := []string{"v1.10.0", "v1.9.3", "v2.0.0-rc.1"}
	semver.Sort(versions)
	fmt.Println(versions, semver.Major("v2.0.0-rc.1"))
	fmt.Println(shortTitle("Golang Tutorial 13: Packages and modules"))
	fmt.Println(shortTitleV2("Golang Tutorial 13"))
}
