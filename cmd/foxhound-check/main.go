package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	sdkDir := flag.String("sdk-dir", os.Getenv("VICTORY_DLSS_DIR"), "path to signed Streamline / DLSS binaries")
	flag.Parse()
	if *sdkDir == "" {
		fmt.Println("Provide --sdk-dir or set VICTORY_DLSS_DIR")
		os.Exit(2)
	}
	dll := filepath.Join(*sdkDir, "nvngx_dlss.dll")
	if info, err := os.Stat(dll); err == nil {
		fmt.Printf("Foxhound SDK OK: %s (%d KB)\n", dll, info.Size()/1024)
		return
	}
	fmt.Fprintf(os.Stderr, "nvngx_dlss.dll not found in %s\n", *sdkDir)
	os.Exit(1)
}
