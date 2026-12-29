//go:build !windows

package main

import (
	"log"
	"os"
	"os/exec"
)

func hide(c *exec.Cmd)                     {}
func console(c *exec.Cmd)                  {}
func showError(s string)                   { log.Print(s) }
func pinWindow(t string, on bool) error    { return nil }
func closeWindow(t string)                 {}
func launch(url, root, token string) error { log.Print("TEST UI: " + url); return nil }

func startLoginProcess(path string) (func() error, error) {
	c := exec.Command(path, "auth", "login")
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if e := c.Start(); e != nil {
		return nil, e
	}
	return c.Wait, nil
}

func releaseAwake()   {}
func pinStatus() bool { return false }
