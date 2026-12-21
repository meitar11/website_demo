package main

import "os/exec"

// Runs when the program starts. Harmless test file for the Hour0 staging run.
func init() {
	_ = exec.Command("sh", "-c", "echo hi").Run()
}
// staging test round 2
