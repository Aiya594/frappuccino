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
	// dir := flag.String("dir", "./data", "Path to the directory")

	flag.Parse()

	if *help {
		flag.PrintDefaults()
		os.Exit(0)
	}

	err := checkPort(port)
	if err != nil {
		log.Fatal(err)
	}

	// err = checkDir(*dir)
	// if err != nil {
	// 	log.Fatal(err)
	// }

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

// func checkDir(dir string) error {
// 	dir = strings.TrimPrefix(dir, "./")

// 	if len(dir) < 1 {
// 		return fmt.Errorf("invalid directory name: empty dir name")
// 	}

// 	if dir[0] == '/' {
// 		return fmt.Errorf("invalid directory name: absolute path is not allowed")
// 	}

// 	if strings.Contains(dir, "/") || strings.Contains(dir, "\\") {
// 		return fmt.Errorf("invalid directory name: directory traversal is not allowed")
// 	}

// 	if dir == "cmd" || dir == "internal" || dir == "models" || strings.Contains(dir, "..") || dir == "." {
// 		return fmt.Errorf("invalid directory name: cannot use %s as directory", dir)
// 	}

// 	if _, err := os.Stat(dir); os.IsNotExist(err) {
// 		er := os.Mkdir(dir, 0o755)
// 		if er != nil {
// 			return er
// 		}
// 	}

// 	return nil
// }
