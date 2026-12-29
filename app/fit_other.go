//go:build !windows

package main

import "errors"

func fitWindow(title string) error                  { return errors.New("Windows desktop fitting unavailable") }
func enableDPI()                                    {}
func startupFit(title string, stop <-chan struct{}) {}
