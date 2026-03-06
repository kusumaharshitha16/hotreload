package watcher

import (
	"log"

	"github.com/fsnotify/fsnotify"
)

func Watch(path string, onChange func()) {

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	err = watcher.Add(path)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Watching folder:", path)

	for {
		select {

		case event := <-watcher.Events:
			log.Println("File changed:", event.Name)
			onChange()

		case err := <-watcher.Errors:
			log.Println("Watcher error:", err)
		}
	}
}
