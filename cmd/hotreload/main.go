package main

import (
	"flag"
	"log"
	"time"

	"hotreload/internal/builder"
	"hotreload/internal/process"
	"hotreload/internal/watcher"
)

func main() {

	root := flag.String("root", ".", "project root")
	build := flag.String("build", "", "build command")
	execCmd := flag.String("exec", "", "run command")

	flag.Parse()

	log.Println("Hotreload starting...")

	restart := func() {

		log.Println("Change detected. Restarting server...")

		process.Stop()

		err := builder.Build(*build)
		if err != nil {
			log.Println("Build failed:", err)
			return
		}

		err = process.Start(*execCmd)
		if err != nil {
			log.Println("Run failed:", err)
		}
	}

	// First build immediately
	restart()

	// Watch files
	watcher.Watch(*root, func() {

		time.Sleep(500 * time.Millisecond) // debounce

		restart()
	})
}
