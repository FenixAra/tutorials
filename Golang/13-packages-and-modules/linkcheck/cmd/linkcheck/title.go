package main

import (
	"example.com/textkit"
	textkitv2 "example.com/textkit/v2"
)

func shortTitle(s string) string { return textkit.Truncate(s, 20) }

func shortTitleV2(s string) (string, bool) { return textkitv2.Truncate(s, 20) }
