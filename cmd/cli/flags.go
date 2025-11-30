package cli

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
)

func InitFlags() string {
	help := flag.Bool("help", false, "Show this screen")
	port := flag.String("port", "8080", "Port number")

	flag.Parse()

	if *help {
		flag.PrintDefaults()
		os.Exit(0)
	}

	err := checkPort(port)
	if err != nil {
		log.Fatal(err)
	}

	if flag.NArg() != 0 {
		log.Fatal("too many arguments")
	}

	return *port
}

func checkPort(fPort *string) error {
	num, err := strconv.Atoi(*fPort)
	if err != nil {
		return fmt.Errorf("Port should be integer: %v", err)
	}
	if num < 1024 || num > 49151 {
		return fmt.Errorf("Invalid port: range from 1024 to 49151")
	}
	return nil
}
