// Copyright 2018-2026 Johannes Weigend
// Licensed under the Apache License, Version 2.0

package main

import (
	"flag"
	"fmt"
)

// Simple test for the Go flag API.
func main() {
	// construct a string flag with a default ip address and a description.
	ip := flag.String("ip", "192.168.1.1", "Overrides the default IP address.")
	port := flag.String("port", "8080", "Overrides the default listen port.")

	// flag.Parse() parses the command line arguments of our program.
	flag.Parse()

	// flag.NFlag() returns the number of command line flags that have been set.
	if flag.NFlag() == 0 {
		fmt.Printf("Program Usage:\n")
		// PrintDefaults() prints a description and the default values to stderr.
		flag.PrintDefaults()
	}

	fmt.Println("\nValue for IP: " + *ip)
	fmt.Println("\nValue for port: " + *port)
}

// END OMIT
