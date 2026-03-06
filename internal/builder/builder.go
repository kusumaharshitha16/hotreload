package builder

import (
	"log"
	"os/exec"
)

func Build(cmd string) error {

	log.Println("Running build command...")

	command := exec.Command("cmd", "/C", cmd)

	command.Stdout = nil
	command.Stderr = nil

	return command.Run()
}
