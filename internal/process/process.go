package process

import (
	"log"
	"os"
	"os/exec"
)

var current *exec.Cmd

func Start(cmd string) error {

	log.Println("Starting server...")

	current = exec.Command("cmd", "/C", cmd)

	current.Stdout = os.Stdout
	current.Stderr = os.Stderr

	return current.Start()
}

func Stop() {

	if current != nil && current.Process != nil {

		log.Println("Stopping server...")

		current.Process.Kill()
		current.Wait()
	}
}
