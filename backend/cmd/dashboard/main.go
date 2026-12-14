// Render a local report from stdin without contacting Telegram.
package main

import (
	"github.com/Zusemar/coursesHack/backend/internal/dashboard"
	"io"
	"log"
	"os"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) > 1 {
		id := os.Args[1]
		if id == "--courses" {
			id = ""
		}
		data, _, err = dashboard.Courses(data, id)
		if err != nil {
			log.Fatal(err)
		}
	}
	if len(os.Args) > 1 && os.Args[1] == "--courses" {
		if _, err = os.Stdout.Write(data); err != nil {
			log.Fatal(err)
		}
		return
	}
	png, err := dashboard.Render(data)
	if err != nil {
		log.Fatal(err)
	}
	if _, err = os.Stdout.Write(png); err != nil {
		log.Fatal(err)
	}
}
