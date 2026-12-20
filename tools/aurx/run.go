// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package main

import (
	"os"
	"os/exec"
)

func cmdRun(_ []string) error {
	cmd := exec.Command("go", "run", ".")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
