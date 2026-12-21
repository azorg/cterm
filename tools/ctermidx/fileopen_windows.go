// File: "fileopen_windows.go"

//go:build windows

package main

import "os"

func openReadNoFollow(path string) (*os.File, error) { return os.Open(path) }
