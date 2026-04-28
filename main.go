package main

import (
	"fmt"
	"os"
)

const version = "1.0.0"

const helpText = `Valpero CLI v` + version + `

USAGE
  valpero <command> [flags] [args]

COMMANDS
  check   <url> [url...]   Check HTTP status, latency and SSL for any URL
  monitors                 List your monitors (requires API key)
  status                   Show dashboard summary (requires API key)
  login   --token=<key>    Save your API key (~/.config/valpero/config.json)
  logout                   Remove saved API key
  version                  Print version

EXAMPLES
  valpero check https://api.myapp.com
  valpero check api.myapp.com staging.myapp.com
  valpero login --token=val_key_xxxxxxxxxxxx
  valpero monitors
  valpero status

Get your API key at https://valpero.com/dashboard/api
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(helpText)
		os.Exit(0)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "check":
		cmdCheck(args)
	case "monitors":
		cmdMonitors(args)
	case "status":
		cmdStatus(args)
	case "login":
		cmdLogin(args)
	case "logout":
		cmdLogout()
	case "version", "--version", "-v":
		fmt.Println("valpero " + version)
	case "help", "--help", "-h":
		fmt.Print(helpText)
	default:
		fmt.Fprintf(os.Stderr, "valpero: unknown command %q\nRun 'valpero help' for usage.\n", cmd)
		os.Exit(1)
	}
}
