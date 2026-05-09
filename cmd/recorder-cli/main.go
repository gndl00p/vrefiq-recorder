// Package main is the operator CLI for vrefiq-recorder: pairing, WiFi
// network management, status checks.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "pair":
		// TODO: vrefiq-recorder pair <6-digit-code>
		fmt.Println("TODO: pair")
	case "wifi":
		// TODO: vrefiq-recorder wifi {add|list|remove}
		fmt.Println("TODO: wifi")
	case "status":
		// TODO: print recorder status (paired? online? unsynced count?)
		fmt.Println("TODO: status")
	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `Usage: vrefiq-recorder <command> [args]

Commands:
  pair <code>           Bond this Pi to a VrefIQ account using a 6-digit code
  wifi add <ssid> <pw>  Add a known WiFi network for auto-upload
  wifi list             List known WiFi networks
  wifi remove <ssid>    Remove a known WiFi network
  status                Show recorder status (paired, online, queued flights)`)
}
