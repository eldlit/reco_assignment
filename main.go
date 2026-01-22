package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"reco/client"
	"sync"
	"syscall"
	"time"

	"github.com/tidwall/pretty"
)

const (
	baseUrl        = "https://app.asana.com/api/1.0/users"
	fileOutputName = "outputJson.json"
)

func main() {

	type workerConfig struct {
		name     string
		interval time.Duration
	}

	workers := []workerConfig{
		{name: "worker1", interval: 30 * time.Second},
		{name: "worker2", interval: 5 * time.Minute},
	}

	c := client.New()

	var token = os.Getenv("AUTH_TOKEN")
	c.SetAuthToken(token)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var writeMu sync.Mutex

	fetch := func(name string) {
		log.Printf("fetching data")
		data := c.Get(baseUrl, nil)

		if data == nil {
			log.Printf("Empty reponse")
			return
		}

		formatted := pretty.Pretty(data)
		if len(formatted) == 0 {
			log.Printf("failed to format json")
			return
		}

		writeMu.Lock()
		defer writeMu.Unlock()
		if err := os.WriteFile(fileOutputName, formatted, 0644); err != nil {
			log.Printf("failed to write file result")
			return
		}
		log.Printf("Successfully saved file")
	}

	var wg sync.WaitGroup
	wg.Add(len(workers))

	for _, cfg := range workers {
		go func(config workerConfig) {
			defer wg.Done()
			fetch(cfg.name)
			ticker := time.NewTicker(cfg.interval)
			defer ticker.Stop()

			for {
				select {
				case <-ctx.Done():
					log.Printf("stopping job")
					return

				case <-ticker.C:
					log.Printf("tick")
					fetch(cfg.name)
				}
			}
		}(cfg)
	}
	<-ctx.Done()
	wg.Wait()

}
